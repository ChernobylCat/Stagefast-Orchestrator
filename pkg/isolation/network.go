package isolation

import (
	"context"
	"fmt"
	"net"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
)

type NetworkIsolator struct {
	docker *client.Client
}

func NewNetworkIsolator(cli *client.Client) *NetworkIsolator {
	return &NetworkIsolator{docker: cli}
}

// CreateTenantNetwork creates an isolated network for a tenant
func (n *NetworkIsolator) CreateTenantNetwork(ctx context.Context, tenantID string) (string, error) {
	networkName := fmt.Sprintf("stagefast_%s", tenantID)

	// Check if network exists
	networks, err := n.docker.NetworkList(ctx, types.NetworkListOptions{})
	if err != nil {
		return "", err
	}

	for _, net := range networks {
		if net.Name == networkName {
			return net.ID, nil
		}
	}

	subnet, gateway := n.calculateSubnet(tenantID)

	// Create isolated network with specific subnet
	resp, err := n.docker.NetworkCreate(ctx, networkName, types.NetworkCreate{
		Driver: "bridge",
		IPAM: &network.IPAM{
			Config: []network.IPAMConfig{
				{
					Subnet:  subnet,
					Gateway: gateway,
				},
			},
		},
		Options: map[string]string{
			"com.docker.network.bridge.enable_icc":           "true", // Inter-container within network
			"com.docker.network.bridge.enable_ip_masquerade": "true",
			"com.docker.network.bridge.host_binding_ipv4":    "0.0.0.0",
		},
		Labels: map[string]string{
			"stagefast.tenant": tenantID,
			"stagefast.type":   "tenant-network",
		},
		Internal: false, // allows outbound internet
	})

	if err != nil {
		return "", fmt.Errorf("creating network: %w", err)
	}

	return resp.ID, nil
}

// CreateEnvironmentNetwork creates a subnet within tenant network
// Note: Docker networks are flat, so typically we just attach containers to the Tenant Network
// but isolate them via firewalls or logic. If we want true sub-subnets, we'd need a custom driver.
// The design called for Environment Networks, but standard Docker bridge is sufficient for MVP.
// We will return the TenantNetworkID here for MVP simplicity, or create a specific one if needed.
func (n *NetworkIsolator) CreateEnvironmentNetwork(ctx context.Context, tenantID, envID string) (string, error) {
	// MVP: For now reusing tenant network to allow communication between DB and App easily
	// Implementation of strict per-env network:

	networkName := fmt.Sprintf("stagefast_%s_%s", tenantID, envID)

	resp, err := n.docker.NetworkCreate(ctx, networkName, types.NetworkCreate{
		Driver: "bridge",
		Options: map[string]string{
			"com.docker.network.bridge.enable_icc": "true",
		},
		Labels: map[string]string{
			"stagefast.tenant": tenantID,
			"stagefast.env":    envID,
			"stagefast.type":   "env-network",
		},
		Internal: true, // No direct internet access, must go through proxy
	})

	if err != nil {
		return "", err
	}

	return resp.ID, nil
}

// Pseudo-implementation for calculating subnets based on tenant ID hash
func (n *NetworkIsolator) calculateSubnet(tenantID string) (string, string) {
	// Mock logic: hashing tenantID to get a unique 2nd octet
	// e.g. 172.20.0.0/16
	// In real world, use an IPAM manager
	return "172.20.0.0/16", "172.20.0.1"
}

// CalculateEnvIP helps assign static IPs if needed
func (n *NetworkIsolator) CalculateEnvIP(subnet string, offset int) (net.IP, error) {
	// ... logic to calculate IP
	return nil, nil
}
