package pgmetrics

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
)

type metric struct {
	desc      *prometheus.Desc
	valueType prometheus.ValueType
	value     func(s *pgxpool.Stat) float64
}

type Collector struct {
	pool    *pgxpool.Pool
	metrics []metric
}

func NewCollector(pool *pgxpool.Pool) *Collector {
	return &Collector{
		pool: pool,
		metrics: []metric{
			gauge("connections_acquired", "Connections currently in use.",
				func(s *pgxpool.Stat) float64 { return float64(s.AcquiredConns()) }),
			gauge("connections_idle", "Idle connections in the pool.",
				func(s *pgxpool.Stat) float64 { return float64(s.IdleConns()) }),
			gauge("connections_constructing", "Connections being established.",
				func(s *pgxpool.Stat) float64 { return float64(s.ConstructingConns()) }),
			gauge("connections_max", "Maximum size of the pool.",
				func(s *pgxpool.Stat) float64 { return float64(s.MaxConns()) }),
			counter("acquires_total", "Successful acquires from the pool.",
				func(s *pgxpool.Stat) float64 { return float64(s.AcquireCount()) }),
			counter("acquire_duration_seconds_total", "Total time spent in successful acquires.",
				func(s *pgxpool.Stat) float64 { return s.AcquireDuration().Seconds() }),
			counter("empty_acquires_total", "Successful acquires that had to wait because the pool was empty.",
				func(s *pgxpool.Stat) float64 { return float64(s.EmptyAcquireCount()) }),
			counter("empty_acquire_wait_seconds_total", "Total time acquires waited because the pool was empty.",
				func(s *pgxpool.Stat) float64 { return s.EmptyAcquireWaitTime().Seconds() }),
			counter("canceled_acquires_total", "Acquires canceled by their context.",
				func(s *pgxpool.Stat) float64 { return float64(s.CanceledAcquireCount()) }),
		},
	}
}

func gauge(name, help string, value func(*pgxpool.Stat) float64) metric {
	return newMetric(name, help, prometheus.GaugeValue, value)
}

func counter(name, help string, value func(*pgxpool.Stat) float64) metric {
	return newMetric(name, help, prometheus.CounterValue, value)
}

func newMetric(name, help string, valueType prometheus.ValueType, value func(*pgxpool.Stat) float64) metric {
	return metric{
		desc:      prometheus.NewDesc("pgxpool_"+name, help, nil, nil),
		valueType: valueType,
		value:     value,
	}
}

func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	for _, m := range c.metrics {
		ch <- m.desc
	}
}

func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	s := c.pool.Stat()
	for _, m := range c.metrics {
		ch <- prometheus.MustNewConstMetric(m.desc, m.valueType, m.value(s))
	}
}
