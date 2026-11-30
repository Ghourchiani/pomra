package config

type Observe struct {
	PollIntervalMS      int `json:"poll_interval_ms"`
	MaxWaitMS           int `json:"max_wait_ms"`
	StableRequiredReads int `json:"stable_required_reads"`
}

func Defaults() Observe {
	return Observe{PollIntervalMS: 50, MaxWaitMS: 2000, StableRequiredReads: 2}
}
