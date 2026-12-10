package main

import "testing"

func TestTopologySummary(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want string
	}{
		{"empty", Config{}, "—"},
		{"one cluster", Config{Clusters: map[string]ClusterConfig{"c1": {}}}, "1 cluster"},
		{"replsets only", Config{Replsets: map[string]ReplsetConfig{"rs1": {}, "rs2": {}}}, "2 RS"},
		{
			"both",
			Config{
				Clusters: map[string]ClusterConfig{"c1": {}, "c2": {}},
				Replsets: map[string]ReplsetConfig{"rs1": {}},
			},
			"2 clusters · 1 RS",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := topologySummary(tt.cfg); got != tt.want {
				t.Fatalf("topologySummary() = %q, want %q", got, tt.want)
			}
		})
	}
}
