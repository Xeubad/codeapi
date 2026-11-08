package service

import (
	"context"
	"errors"
	"sort"
	"time"
)

// ops_tuning_advisor.go — observation-driven resource tuning advisor.
//
// Design contract (docs/RESOURCE_TUNING_DEVELOPMENT_CN.md):
//   - The advisor never mutates pool settings. It produces candidate values
//     plus evidence; the administrator confirms and a restart applies.
//   - Sustained evidence is required: a single spike never generates advice.
//   - Missing, stale or contradictory data yields "insufficient" verdicts
//     instead of guesses — hardware size alone never produces a suggestion.

const (
	// opsAdviceMinSamples is the minimum recent samples needed before any
	// candidate is emitted.
	opsAdviceMinSamples = 5
	// opsAdviceWindowSamples is how many recent samples are examined.
	opsAdviceWindowSamples = 10
	// opsAdviceMaxSampleAge bounds how old the newest sample may be before the
	// whole window is flagged stale.
	opsAdviceMaxSampleAge = 10 * time.Minute
)

// OpsTuningAdviceAction is the recommendation for one tunable value.
type OpsTuningAdviceAction string

const (
	OpsAdviceKeep         OpsTuningAdviceAction = "keep"         // evidence says leave it
	OpsAdviceIncrease     OpsTuningAdviceAction = "increase"     // candidate is higher
	OpsAdviceDecrease     OpsTuningAdviceAction = "decrease"     // candidate is lower
	OpsAdviceUnchanged    OpsTuningAdviceAction = "unchanged"    // candidate equals current
	OpsAdviceInsufficient OpsTuningAdviceAction = "insufficient" // not enough trustworthy data
)

// OpsTuningPoolValues mirrors the four managed pool knobs. Kept as a service
// type so the advisor does not import config.
type OpsTuningPoolValues struct {
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	RedisPoolSize     int
	RedisMinIdleConns int
}

// OpsTuningAdviceItem is one parameter's recommendation with evidence.
type OpsTuningAdviceItem struct {
	Key       string                `json:"key"`
	Current   int                   `json:"current"`
	Candidate int                   `json:"candidate"`
	Action    OpsTuningAdviceAction `json:"action"`
	Reason    string                `json:"reason"`
	Evidence  map[string]any        `json:"evidence,omitempty"`
}

// OpsTuningAdvice is the full advisor output for the ops UI.
type OpsTuningAdvice struct {
	GeneratedAt  time.Time             `json:"generated_at"`
	SampleCount  int                   `json:"sample_count"`
	OldestSample string                `json:"oldest_sample,omitempty"`
	NewestSample string                `json:"newest_sample,omitempty"`
	Stalled      bool                  `json:"stalled"` // pending restart — advice shown but flagged
	Items        []OpsTuningAdviceItem `json:"items"`
	Warnings     []string              `json:"warnings,omitempty"`
}

// OpsResourceTuningAdvisor computes advice from a window of system metrics.
type OpsResourceTuningAdvisor struct {
	now func() time.Time // injectable for deterministic tests
}

// NewOpsResourceTuningAdvisor returns an advisor using the wall clock.
func NewOpsResourceTuningAdvisor() *OpsResourceTuningAdvisor {
	return &OpsResourceTuningAdvisor{now: time.Now}
}

// ListSystemMetrics returns recent global one-minute system metric snapshots,
// newest first. Thin pass-through so the handler stays out of the repository.
func (s *OpsService) ListSystemMetrics(ctx context.Context, limit int) ([]OpsSystemMetricsSnapshot, error) {
	if s == nil || s.opsRepo == nil {
		return nil, errors.New("ops repository unavailable")
	}
	return s.opsRepo.ListSystemMetrics(ctx, 1, limit)
}

// Advise evaluates the metrics window against the running pool values.
// pendingManaged is the saved-but-not-yet-active override (nil when none) and
// is only used to flag a stalled state — the advisor never writes it.
func (a *OpsResourceTuningAdvisor) Advise(
	samples []OpsSystemMetricsSnapshot,
	current OpsTuningPoolValues,
	pendingManaged *OpsTuningPoolValues,
) OpsTuningAdvice {
	out := OpsTuningAdvice{
		GeneratedAt: a.now().UTC(),
		Items:       make([]OpsTuningAdviceItem, 0, 4),
	}
	if pendingManaged != nil {
		out.Stalled = true
		out.Warnings = append(out.Warnings, "pending_restart")
	}

	usables := a.usableSamples(samples)
	out.SampleCount = len(usables)
	if len(usables) > 0 {
		out.NewestSample = usables[0].CreatedAt.UTC().Format(time.RFC3339)
		out.OldestSample = usables[len(usables)-1].CreatedAt.UTC().Format(time.RFC3339)
		if age := a.now().UTC().Sub(usables[0].CreatedAt.UTC()); age > opsAdviceMaxSampleAge {
			out.Warnings = append(out.Warnings, "stale_samples")
		}
	}

	if len(usables) < opsAdviceMinSamples {
		out.Warnings = append(out.Warnings, "insufficient_samples")
		out.Items = append(out.Items,
			a.insufficient("db_max_open_conns", current.DBMaxOpenConns, "need ≥5 recent samples"),
			a.insufficient("db_max_idle_conns", current.DBMaxIdleConns, "need ≥5 recent samples"),
			a.insufficient("redis_pool_size", current.RedisPoolSize, "need ≥5 recent samples"),
			a.insufficient("redis_min_idle_conns", current.RedisMinIdleConns, "need ≥5 recent samples"),
		)
		return out
	}

	if unhealthy := a.unhealthyReasons(usables); len(unhealthy) > 0 {
		out.Warnings = append(out.Warnings, unhealthy...)
		out.Items = append(out.Items,
			a.insufficient("db_max_open_conns", current.DBMaxOpenConns, "dependency unhealthy"),
			a.insufficient("db_max_idle_conns", current.DBMaxIdleConns, "dependency unhealthy"),
			a.insufficient("redis_pool_size", current.RedisPoolSize, "dependency unhealthy"),
			a.insufficient("redis_min_idle_conns", current.RedisMinIdleConns, "dependency unhealthy"),
		)
		return out
	}

	// The historical metrics lack a collector identity, verified dependency
	// budgets and a representative observation window. They cannot establish
	// a safe pool size; do not expose the experimental numeric heuristics as
	// changes that administrators can apply.
	out.Warnings = append(out.Warnings, "capacity_unverified")
	out.Items = append(out.Items,
		a.insufficient("db_max_open_conns", current.DBMaxOpenConns, "capacity and observation window unverified"),
		a.insufficient("db_max_idle_conns", current.DBMaxIdleConns, "capacity and observation window unverified"),
		a.insufficient("redis_pool_size", current.RedisPoolSize, "capacity and observation window unverified"),
		a.insufficient("redis_min_idle_conns", current.RedisMinIdleConns, "capacity and observation window unverified"),
	)
	return out
}

// usableSamples returns the newest ≤ opsAdviceWindowSamples samples with a
// valid timestamp, newest first.
func (a *OpsResourceTuningAdvisor) usableSamples(in []OpsSystemMetricsSnapshot) []OpsSystemMetricsSnapshot {
	out := make([]OpsSystemMetricsSnapshot, 0, len(in))
	for _, m := range in {
		if !m.CreatedAt.IsZero() {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > opsAdviceWindowSamples {
		out = out[:opsAdviceWindowSamples]
	}
	return out
}

func (a *OpsResourceTuningAdvisor) unhealthyReasons(samples []OpsSystemMetricsSnapshot) []string {
	var reasons []string
	dbDown, redisDown := 0, 0
	for i := range samples {
		if samples[i].DBOK != nil && !*samples[i].DBOK {
			dbDown++
		}
		if samples[i].RedisOK != nil && !*samples[i].RedisOK {
			redisDown++
		}
	}
	// Only flag when the dependency was unhealthy in a majority of the window;
	// a transient blip should not suppress advice.
	if dbDown > len(samples)/2 {
		reasons = append(reasons, "db_unhealthy")
	}
	if redisDown > len(samples)/2 {
		reasons = append(reasons, "redis_unhealthy")
	}
	return reasons
}

func (a *OpsResourceTuningAdvisor) insufficient(key string, current int, why string) OpsTuningAdviceItem {
	return OpsTuningAdviceItem{
		Key: key, Current: current, Candidate: current,
		Action: OpsAdviceInsufficient, Reason: why,
	}
}
