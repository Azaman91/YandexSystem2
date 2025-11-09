package main

type TrafficClient interface {
	GetTrafficLevel(lat, lng float64) int // 1–5
}

func GetTrafficMultiplier(trafficLevel int) float64 {
	return 1.0 + float64(trafficLevel-1)*0.1
}

type RealTrafficClient struct{}

var Trafic = 3 // заглушка,как так баллы пробок получают через камер

func (c *RealTrafficClient) GetTrafficLevel(lat float64, lng float64) int {
	return Trafic
}
