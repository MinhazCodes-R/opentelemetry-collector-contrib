// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package metrics

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	common "skywalking.apache.org/repo/goapi/collect/common/v3"
	agent "skywalking.apache.org/repo/goapi/collect/language/agent/v3"
)

func TestSwMetricsToMetricsOptionalFields(t *testing.T) {
	tests := []struct {
		name      string
		jvmMetric *agent.JVMMetric
		hasThread bool
		hasCPU    bool
	}{
		{name: "no thread and no cpu", jvmMetric: &agent.JVMMetric{Time: 1}},
		{name: "no cpu", jvmMetric: &agent.JVMMetric{Time: 1, Thread: &agent.Thread{}}, hasThread: true},
		{name: "no thread", jvmMetric: &agent.JVMMetric{Time: 1, Cpu: &common.CPU{}}, hasCPU: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			md := SwMetricsToMetrics(&agent.JVMMetricCollection{Metrics: []*agent.JVMMetric{tt.jvmMetric}})

			metrics := md.ResourceMetrics().At(0).ScopeMetrics().At(0).Metrics()
			var names []string
			for i := range metrics.Len() {
				names = append(names, metrics.At(i).Name())
			}
			assert.Equal(t, tt.hasThread, slices.Contains(names, ThreadCountName))
			assert.Equal(t, tt.hasCPU, slices.Contains(names, CPUUtilizationName))
		})
	}
}
