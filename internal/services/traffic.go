package services

import (
	"mon-mikrotik/internal/utils"
	"strconv"
	"time"
)

type TrafficData struct {
	RxBps     uint64  `json:"rx_bps"`  // Receive bits per second
	TxBps     uint64  `json:"tx_bps"`  // Transmit bits per second
	RxMbps    float64 `json:"rx_mbps"` // Receive Mbps
	TxMbps    float64 `json:"tx_mbps"` // Transmit Mbps
	Timestamp int64   `json:"timestamp"`
}

// GetInterfaceTraffic monitors traffic on a specific interface
// Uses /interface/monitor-traffic command which returns real-time bps
func GetInterfaceTraffic(host, username, password, interfaceName string) (*TrafficData, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	// Run /interface/monitor-traffic with once=yes to get single reading
	reply, err := client.Run("/interface/monitor-traffic",
		"=interface="+interfaceName,
		"=once=",
	)
	if err != nil {
		return nil, err
	}

	data := &TrafficData{
		Timestamp: time.Now().Unix(),
	}

	for _, re := range reply.Re {
		// rx-bits-per-second
		if rxBps, ok := re.Map["rx-bits-per-second"]; ok {
			data.RxBps, _ = strconv.ParseUint(rxBps, 10, 64)
			data.RxMbps = float64(data.RxBps) / (1024 * 1024)
		}

		// tx-bits-per-second
		if txBps, ok := re.Map["tx-bits-per-second"]; ok {
			data.TxBps, _ = strconv.ParseUint(txBps, 10, 64)
			data.TxMbps = float64(data.TxBps) / (1024 * 1024)
		}
	}

	return data, nil
}
