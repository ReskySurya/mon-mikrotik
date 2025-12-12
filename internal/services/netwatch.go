package services

import (
	"mon-mikrotik/internal/utils"
)

type NetwatchData struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Type     string `json:"type"` // icmp, tcp-conn, http-get, simple
	Interval string `json:"interval"`
	Timeout  string `json:"timeout"`
	Status   string `json:"status"` // up, down, unknown
	Since    string `json:"since"`
	Comment  string `json:"comment"`
	Disabled bool   `json:"disabled"`
}

func GetNetwatchData(host, username, password string) ([]NetwatchData, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	reply, err := client.Run("/tool/netwatch/print")
	if err != nil {
		return nil, err
	}

	list := []NetwatchData{}

	for _, re := range reply.Re {
		item := NetwatchData{
			ID:       re.Map[".id"],
			Name:     re.Map["name"],
			Host:     re.Map["host"],
			Type:     re.Map["type"],
			Interval: re.Map["interval"],
			Timeout:  re.Map["timeout"],
			Status:   re.Map["status"],
			Since:    re.Map["since"],
			Comment:  re.Map["comment"],
		}

		// Parse disabled status
		if disabled, ok := re.Map["disabled"]; ok {
			item.Disabled = disabled == "true" || disabled == "yes"
		}

		list = append(list, item)
	}

	return list, nil
}
