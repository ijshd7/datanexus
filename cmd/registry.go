package cmd

import (
	"sync"

	"github.com/ijshd7/datanexus/internal/datasource"
	"github.com/ijshd7/datanexus/internal/datasource/alphavantage"
	"github.com/ijshd7/datanexus/internal/datasource/fbi"
	"github.com/ijshd7/datanexus/internal/datasource/fred"
	"github.com/ijshd7/datanexus/internal/datasource/noaa"
	"github.com/ijshd7/datanexus/internal/datasource/worldbank"
)

var (
	registryOnce sync.Once
	globalReg    *datasource.Registry
)

func getRegistry() *datasource.Registry {
	registryOnce.Do(func() {
		globalReg = datasource.NewRegistry()
		globalReg.Register(fred.New())
		globalReg.Register(worldbank.New())
		globalReg.Register(alphavantage.New())
		globalReg.Register(noaa.New())
		globalReg.Register(fbi.New())
	})
	return globalReg
}
