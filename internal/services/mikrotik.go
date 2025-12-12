package services

import (
	"mon-mikrotik/internal/utils"
)

// GetSysName returns the system identity name from MikroTik
func GetSysName(host, username, password string) (string, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return "", err
	}
	defer client.Close()

	// Run /system/identity/print
	reply, err := client.Run("/system/identity/print")
	if err != nil {
		return "", err
	}

	for _, re := range reply.Re {
		if name, ok := re.Map["name"]; ok {
			return name, nil
		}
	}

	return "", nil
}
