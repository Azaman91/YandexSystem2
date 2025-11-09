package main

type WeatherCondition int

var Pricekm float64

const (
	Clear WeatherCondition = iota
	Rain
	HeavyRain
	Snow
)

type WeatherData struct {
	Condition WeatherCondition
	WindSpeed int
}

func GetWeatherMultiplier(wether WeatherData) float64 {
	multiplier := 1.0
	if wether.Condition == HeavyRain {
		multiplier += 0.2
	} else if wether.Condition == Snow {
		multiplier += 0.15
	} else if wether.Condition == Rain {
		multiplier += 0.125
	}

	if wether.WindSpeed > 15 {
		multiplier += 0.1
	}

	return multiplier
}
