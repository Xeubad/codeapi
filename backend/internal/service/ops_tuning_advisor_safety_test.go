//go:build unit

package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTuningAdvisorWithUnverifiedCapacityDoesNotProposeChanges(t *testing.T) {
	advisor := NewOpsResourceTuningAdvisor()
	advisor.now = advisorNow
	current := OpsTuningPoolValues{DBMaxOpenConns: 100, DBMaxIdleConns: 80, RedisPoolSize: 100, RedisMinIdleConns: 80}
	samples := windowSamples(t, 10, func(at time.Time) OpsSystemMetricsSnapshot {
		return makeSample(at, 0, 90, 0, 2, 1, true, true)
	})
	result := advisor.Advise(samples, current, nil)
	for _, item := range result.Items {
		require.Equal(t, OpsAdviceInsufficient, item.Action, item.Key)
		require.Equal(t, item.Current, item.Candidate, item.Key)
	}
}

func TestTuningAdvisorDoesNotRecommendOnStaleOrPendingData(t *testing.T) {
	advisor := NewOpsResourceTuningAdvisor()
	advisor.now = advisorNow
	current := OpsTuningPoolValues{DBMaxOpenConns: 100, DBMaxIdleConns: 20, RedisPoolSize: 100, RedisMinIdleConns: 10}
	for _, pending := range []bool{false, true} {
		samples := windowSamples(t, 10, func(at time.Time) OpsSystemMetricsSnapshot {
			return makeSample(at.Add(-time.Hour), 1, 1, 0, 2, 1, true, true)
		})
		var override *OpsTuningPoolValues
		if pending {
			override = &current
		}
		result := advisor.Advise(samples, current, override)
		for _, item := range result.Items {
			require.Equal(t, OpsAdviceInsufficient, item.Action)
			require.Equal(t, item.Current, item.Candidate)
		}
	}
}
