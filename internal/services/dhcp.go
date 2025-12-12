package services

import (
	"mon-mikrotik/internal/utils"
	"strconv"
)

// DHCPLease represents a DHCP lease entry from MikroTik
type DHCPLease struct {
	ID            string `json:"id"`
	Address       string `json:"address"`        // IP address assigned
	MacAddress    string `json:"mac_address"`    // Client MAC address
	ClientID      string `json:"client_id"`      // Client ID
	Hostname      string `json:"hostname"`       // Client hostname
	Server        string `json:"server"`         // DHCP server name
	Status        string `json:"status"`         // bound, waiting, offered
	ExpiresAfter  string `json:"expires_after"`  // Time until expiration
	LastSeen      string `json:"last_seen"`      // Last seen time
	ActiveAddress string `json:"active_address"` // Active address
	ActiveMac     string `json:"active_mac"`     // Active MAC
	Dynamic       bool   `json:"dynamic"`        // Is dynamic lease
	Disabled      bool   `json:"disabled"`       // Is disabled
	Blocked       bool   `json:"blocked"`        // Is blocked
	Comment       string `json:"comment"`        // Comment
}

// GetDHCPLeases returns all DHCP leases from MikroTik
func GetDHCPLeases(host, username, password string) ([]DHCPLease, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	// Run /ip/dhcp-server/lease/print
	reply, err := client.Run("/ip/dhcp-server/lease/print")
	if err != nil {
		return nil, err
	}

	leases := []DHCPLease{}

	for _, re := range reply.Re {
		lease := DHCPLease{
			ID:            re.Map[".id"],
			Address:       re.Map["address"],
			MacAddress:    re.Map["mac-address"],
			ClientID:      re.Map["client-id"],
			Hostname:      re.Map["host-name"],
			Server:        re.Map["server"],
			Status:        re.Map["status"],
			ExpiresAfter:  re.Map["expires-after"],
			LastSeen:      re.Map["last-seen"],
			ActiveAddress: re.Map["active-address"],
			ActiveMac:     re.Map["active-mac-address"],
			Comment:       re.Map["comment"],
		}

		// Parse boolean fields
		if dynamic, ok := re.Map["dynamic"]; ok {
			lease.Dynamic = dynamic == "true" || dynamic == "yes"
		}
		if disabled, ok := re.Map["disabled"]; ok {
			lease.Disabled = disabled == "true" || disabled == "yes"
		}
		if blocked, ok := re.Map["blocked"]; ok {
			lease.Blocked = blocked == "true" || blocked == "yes"
		}

		leases = append(leases, lease)
	}

	return leases, nil
}

// DHCPLeaseStats represents statistics about DHCP leases
type DHCPLeaseStats struct {
	TotalLeases   int            `json:"total_leases"`
	ActiveLeases  int            `json:"active_leases"` // Status = bound
	DynamicLeases int            `json:"dynamic_leases"`
	StaticLeases  int            `json:"static_leases"`
	BlockedLeases int            `json:"blocked_leases"`
	ServerCounts  map[string]int `json:"server_counts"` // Count per DHCP server
}

// GetDHCPLeaseStats returns statistics about DHCP leases
func GetDHCPLeaseStats(host, username, password string) (*DHCPLeaseStats, error) {
	leases, err := GetDHCPLeases(host, username, password)
	if err != nil {
		return nil, err
	}

	stats := &DHCPLeaseStats{
		TotalLeases:  len(leases),
		ServerCounts: make(map[string]int),
	}

	for _, lease := range leases {
		// Count by status
		if lease.Status == "bound" {
			stats.ActiveLeases++
		}

		// Count dynamic vs static
		if lease.Dynamic {
			stats.DynamicLeases++
		} else {
			stats.StaticLeases++
		}

		// Count blocked
		if lease.Blocked {
			stats.BlockedLeases++
		}

		// Count by server
		if lease.Server != "" {
			stats.ServerCounts[lease.Server]++
		}
	}

	return stats, nil
}

// GetActiveLeases returns only active (bound) DHCP leases
func GetActiveLeases(host, username, password string) ([]DHCPLease, error) {
	leases, err := GetDHCPLeases(host, username, password)
	if err != nil {
		return nil, err
	}

	activeLeases := []DHCPLease{}
	for _, lease := range leases {
		if lease.Status == "bound" {
			activeLeases = append(activeLeases, lease)
		}
	}

	return activeLeases, nil
}

// DHCPServer represents a DHCP server configuration
type DHCPServer struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Interface     string `json:"interface"`
	AddressPool   string `json:"address_pool"`
	LeaseTime     string `json:"lease_time"`
	Disabled      bool   `json:"disabled"`
	Authoritative string `json:"authoritative"`
}

// GetDHCPServers returns all DHCP server configurations
func GetDHCPServers(host, username, password string) ([]DHCPServer, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	// Run /ip/dhcp-server/print
	reply, err := client.Run("/ip/dhcp-server/print")
	if err != nil {
		return nil, err
	}

	servers := []DHCPServer{}

	for _, re := range reply.Re {
		server := DHCPServer{
			ID:            re.Map[".id"],
			Name:          re.Map["name"],
			Interface:     re.Map["interface"],
			AddressPool:   re.Map["address-pool"],
			LeaseTime:     re.Map["lease-time"],
			Authoritative: re.Map["authoritative"],
		}

		if disabled, ok := re.Map["disabled"]; ok {
			server.Disabled = disabled == "true" || disabled == "yes"
		}

		servers = append(servers, server)
	}

	return servers, nil
}

// DHCPPool represents a DHCP address pool
type DHCPPool struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Ranges   string `json:"ranges"`
	NextPool string `json:"next_pool"`
}

// GetDHCPPools returns all DHCP address pools
func GetDHCPPools(host, username, password string) ([]DHCPPool, error) {
	client, err := utils.ConnectMikrotik(host, username, password)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	// Run /ip/pool/print
	reply, err := client.Run("/ip/pool/print")
	if err != nil {
		return nil, err
	}

	pools := []DHCPPool{}

	for _, re := range reply.Re {
		pool := DHCPPool{
			ID:       re.Map[".id"],
			Name:     re.Map["name"],
			Ranges:   re.Map["ranges"],
			NextPool: re.Map["next-pool"],
		}
		pools = append(pools, pool)
	}

	return pools, nil
}

// Unused import guard
var _ = strconv.Itoa
