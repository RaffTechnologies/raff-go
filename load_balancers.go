package raff

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/rafftechnologies/raff-go/spec"
)

// LoadBalancer shares visitors between the servers of a VPC.
type LoadBalancer = spec.LoadBalancer

// LoadBalancerListener sends one port of the load balancer to one port of the servers. Its Protocol is
// spec.LoadBalancerListenerProtocolTCP when it is nil, or HTTP or HTTPS. HTTPS needs Domains on the load balancer.
type LoadBalancerListener = spec.LoadBalancerListener

// LoadBalancerRule sends a domain, a path or both to another port or to other servers.
type LoadBalancerRule = spec.LoadBalancerRule

// LoadBalancerDomainState is how far the certificate of a domain is: "waiting", "issuing", "active" or "failed".
type LoadBalancerDomainState = spec.LoadBalancerDomainState

// LoadBalancerHealthCheck is how a listener sees that a server works.
type LoadBalancerHealthCheck = spec.LoadBalancerHealthCheck

// LoadBalancerTargets are the servers that get the traffic, one by one or by tag.
type LoadBalancerTargets = spec.LoadBalancerTargets

// LoadBalancerTargetState is one server on one port.
type LoadBalancerTargetState = spec.LoadBalancerTargetState

// LoadBalancerSize says how many connections a load balancer holds open at once: spec.LoadBalancerSizeSmall,
// spec.LoadBalancerSizeMedium or spec.LoadBalancerSizeLarge.
type LoadBalancerSize = spec.LoadBalancerSize

// LoadBalancerNewVPC is a VPC that is created with a load balancer.
type LoadBalancerNewVPC = spec.LoadBalancerNewVPC

// CreateLoadBalancerRequest is the request body for creating a load balancer, with VpcID or NewVpc.
type CreateLoadBalancerRequest = spec.CreateLoadBalancerRequest

// UpdateLoadBalancerRequest is the request body for changing a load balancer. Nil fields stay as they are.
type UpdateLoadBalancerRequest = spec.UpdateLoadBalancerRequest

// ChangeLoadBalancerIPRequest names the address a load balancer gets: a free reserved one, or the one of a server.
type ChangeLoadBalancerIPRequest = spec.ChangeLoadBalancerIPRequest

// LoadBalancerAddressChange is a change of the public address that is under way.
type LoadBalancerAddressChange = spec.LoadBalancerAddressChange

// LoadBalancerListOptions are the query parameters for listing load balancers.
type LoadBalancerListOptions = spec.ListLoadBalancersParams

// LoadBalancerService handles communication with the load balancer endpoints. A load balancer is in the
// project of its VPC, so no call needs a project.
type LoadBalancerService interface {
	List(ctx context.Context, opts *LoadBalancerListOptions) ([]LoadBalancer, *Response, error)
	Get(ctx context.Context, loadBalancerID string) (*LoadBalancer, *Response, error)
	// Create answers at once with status "creating"; ask Get until it is "active" or "failed".
	Create(ctx context.Context, req *CreateLoadBalancerRequest) (*LoadBalancer, *Response, error)
	// Update keeps the fields that are nil. Listeners and Domains replace the whole list, and Targets replaces all of
	// them, StandbyRegion too. An HTTPS port is refused while port 80 is TCP. A bigger Size or a backup gateway
	// (HaEnabled) is paid first when BillingType is subscription; the error is a 402 when it cannot be.
	Update(ctx context.Context, loadBalancerID string, req *UpdateLoadBalancerRequest) (*LoadBalancer, *Response, error)
	// ChangeIP gives a running load balancer another address of the account. It answers at once; AddressChange is set
	// until it is done, and AddressError says why it was given up.
	ChangeIP(ctx context.Context, loadBalancerID string, req *ChangeLoadBalancerIPRequest) (*LoadBalancer, *Response, error)
	// Delete answers at once; Get answers 404 when it is gone.
	Delete(ctx context.Context, loadBalancerID string) (*Response, error)
	// WaitForActive waits until the newest settings run, after a create or a change. It fails when the load
	// balancer could not be created, is deleted, or ctx ends. It does not wait for certificates: they need the
	// domains' DNS records first, see DomainStates.
	WaitForActive(ctx context.Context, loadBalancerID string) (*LoadBalancer, error)
	// WaitForIP waits after ChangeIP until the change of the address is over. It fails when the change was given up, and
	// the load balancer kept its old address.
	WaitForIP(ctx context.Context, loadBalancerID string) (*LoadBalancer, error)
	// WaitForDeleted waits until the load balancer is gone.
	WaitForDeleted(ctx context.Context, loadBalancerID string) error
}

// LoadBalancerServiceOp implements LoadBalancerService.
type LoadBalancerServiceOp struct {
	client *Client
}

var _ LoadBalancerService = &LoadBalancerServiceOp{}

func (s *LoadBalancerServiceOp) List(ctx context.Context, opts *LoadBalancerListOptions) ([]LoadBalancer, *Response, error) {
	resp, err := s.client.spec.ListLoadBalancersWithResponse(ctx, opts)
	if err != nil {
		return nil, nil, err
	}
	if resp.JSON200 == nil {
		return nil, responseFrom(resp.HTTPResponse, 0), errorFromResponse(resp.StatusCode(), resp.Body)
	}
	return resp.JSON200.LoadBalancers, responseFrom(resp.HTTPResponse, 0), nil
}

func (s *LoadBalancerServiceOp) Get(ctx context.Context, loadBalancerID string) (*LoadBalancer, *Response, error) {
	id, err := parseUUID(loadBalancerID)
	if err != nil {
		return nil, nil, err
	}
	resp, err := s.client.spec.GetLoadBalancerWithResponse(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if resp.JSON200 == nil {
		return nil, responseFrom(resp.HTTPResponse, 0), errorFromResponse(resp.StatusCode(), resp.Body)
	}
	return resp.JSON200, responseFrom(resp.HTTPResponse, 0), nil
}

func (s *LoadBalancerServiceOp) Create(ctx context.Context, req *CreateLoadBalancerRequest) (*LoadBalancer, *Response, error) {
	resp, err := s.client.spec.CreateLoadBalancerWithResponse(ctx, *req)
	if err != nil {
		return nil, nil, err
	}
	if resp.JSON202 == nil {
		return nil, responseFrom(resp.HTTPResponse, 0), errorFromResponse(resp.StatusCode(), resp.Body)
	}
	return resp.JSON202, responseFrom(resp.HTTPResponse, 0), nil
}

func (s *LoadBalancerServiceOp) Update(ctx context.Context, loadBalancerID string, req *UpdateLoadBalancerRequest) (*LoadBalancer, *Response, error) {
	id, err := parseUUID(loadBalancerID)
	if err != nil {
		return nil, nil, err
	}
	resp, err := s.client.spec.UpdateLoadBalancerWithResponse(ctx, id, *req)
	if err != nil {
		return nil, nil, err
	}
	if resp.JSON200 == nil {
		return nil, responseFrom(resp.HTTPResponse, 0), errorFromResponse(resp.StatusCode(), resp.Body)
	}
	return resp.JSON200, responseFrom(resp.HTTPResponse, 0), nil
}

func (s *LoadBalancerServiceOp) ChangeIP(ctx context.Context, loadBalancerID string, req *ChangeLoadBalancerIPRequest) (*LoadBalancer, *Response, error) {
	id, err := parseUUID(loadBalancerID)
	if err != nil {
		return nil, nil, err
	}
	resp, err := s.client.spec.ChangeLoadBalancerIPWithResponse(ctx, id, *req)
	if err != nil {
		return nil, nil, err
	}
	if resp.JSON202 == nil {
		return nil, responseFrom(resp.HTTPResponse, 0), errorFromResponse(resp.StatusCode(), resp.Body)
	}
	return resp.JSON202, responseFrom(resp.HTTPResponse, 0), nil
}

func (s *LoadBalancerServiceOp) Delete(ctx context.Context, loadBalancerID string) (*Response, error) {
	id, err := parseUUID(loadBalancerID)
	if err != nil {
		return nil, err
	}
	resp, err := s.client.spec.DeleteLoadBalancerWithResponse(ctx, id)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode() >= 400 {
		return responseFrom(resp.HTTPResponse, 0), errorFromResponse(resp.StatusCode(), resp.Body)
	}
	return responseFrom(resp.HTTPResponse, 0), nil
}

// loadBalancerPollInterval is how often the waiters ask. A variable for the tests.
var loadBalancerPollInterval = 5 * time.Second

func (s *LoadBalancerServiceOp) WaitForActive(ctx context.Context, loadBalancerID string) (*LoadBalancer, error) {
	return s.wait(ctx, loadBalancerID, func(lb *LoadBalancer, err error) (bool, error) {
		if err != nil {
			return false, err
		}
		switch lb.Status {
		case "active":
			return true, nil
		case "failed":
			return false, fmt.Errorf("load balancer %s could not be created: %s", loadBalancerID, StringValue(lb.StatusDetail))
		case "deleting":
			return false, fmt.Errorf("load balancer %s is being deleted", loadBalancerID)
		}
		return false, nil
	})
}

func (s *LoadBalancerServiceOp) WaitForIP(ctx context.Context, loadBalancerID string) (*LoadBalancer, error) {
	return s.wait(ctx, loadBalancerID, func(lb *LoadBalancer, err error) (bool, error) {
		switch {
		case err != nil:
			return false, err
		case lb.Status == "deleting":
			return false, fmt.Errorf("load balancer %s is being deleted", loadBalancerID)
		case lb.AddressChange != nil:
			return false, nil
		case StringValue(lb.AddressError) != "":
			return false, fmt.Errorf("load balancer %s keeps its address: %s", loadBalancerID, StringValue(lb.AddressError))
		}
		return true, nil
	})
}

func (s *LoadBalancerServiceOp) WaitForDeleted(ctx context.Context, loadBalancerID string) error {
	_, err := s.wait(ctx, loadBalancerID, func(_ *LoadBalancer, err error) (bool, error) {
		var refused *ErrorResponse
		if errors.As(err, &refused) && refused.StatusCode == http.StatusNotFound {
			return true, nil
		}
		return false, err
	})
	return err
}

// wait asks until done says so or fails. A call that got no answer, a 429 or a 5xx is asked again: the load
// balancer goes on without us.
func (s *LoadBalancerServiceOp) wait(ctx context.Context, id string, done func(*LoadBalancer, error) (bool, error)) (*LoadBalancer, error) {
	if _, err := parseUUID(id); err != nil {
		return nil, err
	}
	t := time.NewTicker(loadBalancerPollInterval)
	defer t.Stop()
	for {
		lb, _, err := s.Get(ctx, id)
		var refused *ErrorResponse
		again := err != nil && (!errors.As(err, &refused) || refused.StatusCode == http.StatusTooManyRequests || refused.StatusCode >= 500)
		if !again {
			if ok, err := done(lb, err); ok || err != nil {
				return lb, err
			}
		}
		select {
		case <-ctx.Done():
			return lb, ctx.Err()
		case <-t.C:
		}
	}
}
