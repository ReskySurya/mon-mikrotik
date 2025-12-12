package services

import (
	"mon-mikrotik/internal/utils"
	"strconv"
)

type InterfaceInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Running  bool   `json:"running"`
	Disabled bool   `json:"disabled"`
	// Traffic stats
	RxByte uint64 `json:"rx_byte"`
	TxByte uint64 `json:"tx_byte"`
	// Error & Drop stats
	RxError uint64 `json:"rx_error"`
	TxError uint64 `json:"tx_error"`
	RxDrop  uint64 `json:"rx_drop"`
	TxDrop  uint64 `json:"tx_drop"`
	// Link status
	LinkDowns uint64 `json:"link_downs"`
}

// GetInterfaceList returns list of interfaces from MikroTik with stats
func GetInterfaceList(host, username, password string) ([]InterfaceInfo, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	// Run /interface/print with stats
	reply, err := client.Run("/interface/print",
		"=.proplist=.id,name,type,running,disabled,rx-byte,tx-byte,rx-error,tx-error,rx-drop,tx-drop,link-downs",
	)
	if err != nil {
		return nil, err
	}

	interfaces := []InterfaceInfo{}

	for _, re := range reply.Re {
		iface := InterfaceInfo{
			ID:   re.Map[".id"],
			Name: re.Map["name"],
			Type: re.Map["type"],
		}

		// Parse running status
		if running, ok := re.Map["running"]; ok {
			iface.Running = running == "true" || running == "yes"
		}

		// Parse disabled status
		if disabled, ok := re.Map["disabled"]; ok {
			iface.Disabled = disabled == "true" || disabled == "yes"
		}

		// Parse traffic stats
		if rxByte, ok := re.Map["rx-byte"]; ok {
			iface.RxByte, _ = strconv.ParseUint(rxByte, 10, 64)
		}
		if txByte, ok := re.Map["tx-byte"]; ok {
			iface.TxByte, _ = strconv.ParseUint(txByte, 10, 64)
		}

		// Parse error stats
		if rxError, ok := re.Map["rx-error"]; ok {
			iface.RxError, _ = strconv.ParseUint(rxError, 10, 64)
		}
		if txError, ok := re.Map["tx-error"]; ok {
			iface.TxError, _ = strconv.ParseUint(txError, 10, 64)
		}

		// Parse drop stats
		if rxDrop, ok := re.Map["rx-drop"]; ok {
			iface.RxDrop, _ = strconv.ParseUint(rxDrop, 10, 64)
		}
		if txDrop, ok := re.Map["tx-drop"]; ok {
			iface.TxDrop, _ = strconv.ParseUint(txDrop, 10, 64)
		}

		// Parse link-downs count
		if linkDowns, ok := re.Map["link-downs"]; ok {
			iface.LinkDowns, _ = strconv.ParseUint(linkDowns, 10, 64)
		}

		interfaces = append(interfaces, iface)
	}

	return interfaces, nil
}
