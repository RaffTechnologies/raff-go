package raff

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rafftechnologies/raff-go/spec"
)

const (
	testLBID  = "e48aeebe-e314-4bd6-ab21-350e24b346f4"
	testVPCID = "fc2ab70f-86b8-471a-b06d-83c0910caac7"
	// What the API sends while one is being built: every field, the empty ones too.
	testLBJSON = `{"id":"` + testLBID + `","account_id":"` + testProjectID + `","project_id":"` + testProjectID + `","vpc_id":"` + testVPCID + `",` +
		`"vpc_name":"production","name":"shop-lb","region":"us-east","status":"creating","status_detail":"","public_ip":"",` +
		`"listeners":[{"port":80,"target_port":80,"balance":"roundrobin","proxy_protocol":false,"allowed_cidrs":[],` +
		`"health_check":{"type":"tcp","path":"","interval_s":5,"fall":3,"rise":2}}],` +
		`"targets":{"server_ids":["` + testVMID + `"],"tag_id":"","standby_region":""},` +
		`"target_states":[{"server_id":"` + testVMID + `","name":"web-01","address":"10.20.0.4","port":80,"state":"unknown","reason":""}],` +
		`"gateways_online":0,"connections":0,"max_connections":10000,"price_per_hour":0.0137,"price_per_month":9.99,` +
		`"size":"small","ha_enabled":false,"billing_type":"subscription","connecting_server_ids":["` + testVMID + `"],` +
		`"created_at":"2026-12-24T13:21:11.123456Z","updated_at":"2026-12-24T13:21:11.123456Z"}`
	testLBSmall = `{"id":2,"size":"small","ha_enabled":false,"memory_mb":1024,"vcpus":1,"price_per_hour":0.0137,"monthly_price":9.99,"yearly_price":119.88,"twenty_four_month_price":239.76,"max_connections":10000,"regions":["us-east"]}`
)

func TestLoadBalancersCreate(t *testing.T) {
	srv, got := tagServer(t, http.StatusAccepted, testLBJSON)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	vpc := uuid.MustParse(testVPCID)
	lb, _, err := client.LoadBalancers.Create(context.Background(), &CreateLoadBalancerRequest{
		Name: "shop-lb", VpcID: &vpc, Listeners: []LoadBalancerListener{{Port: 80}},
		Targets: &LoadBalancerTargets{ServerIds: &[]uuid.UUID{uuid.MustParse(testVMID)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.method != "POST" || got.path != "/api/v1/load-balancers" || got.project != "" {
		t.Errorf("request: %+v", got)
	}
	want := `{"listeners":[{"port":80}],"name":"shop-lb","targets":{"server_ids":["` + testVMID + `"]},"vpc_id":"` + testVPCID + `"}`
	if strings.TrimSpace(got.body) != want {
		t.Errorf("body: %s", got.body)
	}
	if lb.Status != "creating" || lb.PublicIP != "" || lb.Listeners[0].Port != 80 || StringValue(lb.Targets.TagID) != "" {
		t.Errorf("answer: %+v", lb)
	}
	if lb.Size != spec.LoadBalancerSizeSmall || lb.HaEnabled || lb.BillingType != spec.LoadBalancerBillingTypeSubscription || lb.ConnectingServerIds == nil || len(*lb.ConnectingServerIds) != 1 {
		t.Errorf("size and joining servers: %+v", lb)
	}
}

func TestLoadBalancersCreateWithNewVPC(t *testing.T) {
	srv, got := tagServer(t, http.StatusAccepted, testLBJSON)
	size := spec.LoadBalancerSizeMedium
	_, _, err := NewFromToken("test", SetBaseURL(srv.URL)).LoadBalancers.Create(context.Background(), &CreateLoadBalancerRequest{
		Name: "shop-lb", NewVpc: &LoadBalancerNewVPC{Name: "shop"}, Size: &size, HaEnabled: Bool(true), Listeners: []LoadBalancerListener{{Port: 80}},
		Targets: &LoadBalancerTargets{ServerIds: &[]uuid.UUID{uuid.MustParse(testVMID)}, StandbyRegion: String("eu-central")},
	})
	want := `{"ha_enabled":true,"listeners":[{"port":80}],"name":"shop-lb","new_vpc":{"name":"shop"},"size":"medium",` +
		`"targets":{"server_ids":["` + testVMID + `"],"standby_region":"eu-central"}}`
	if err != nil || strings.TrimSpace(got.body) != want {
		t.Errorf("%v, body: %s", err, got.body)
	}
}

func TestLoadBalancersHTTPS(t *testing.T) {
	answer := strings.NewReplacer(
		`"listeners":[{"port":80,"target_port":80,`, `"domains":["example.com"],"domain_states":[{"domain":"example.com","status":"waiting","detail":"Point this domain to 203.0.113.24 with an A record.","expires_at":null}],`+
			`"listeners":[{"port":443,"protocol":"https","sticky":true,"rules":[{"domain":"","path":"/api","target_port":8080,"server_ids":[]}],"target_port":80,`,
		`"port":80,"state":"unknown"`, `"port":443,"target_port":8080,"rule":1,"state":"unknown"`).Replace(testLBJSON)
	srv, got := tagServer(t, http.StatusAccepted, answer)
	https := spec.LoadBalancerListenerProtocolHTTPS
	lb, _, err := NewFromToken("test", SetBaseURL(srv.URL)).LoadBalancers.Create(context.Background(), &CreateLoadBalancerRequest{
		Name: "shop-lb", Domains: &[]string{"example.com"},
		Listeners: []LoadBalancerListener{{Port: 443, Protocol: &https, Sticky: Bool(true), Rules: &[]LoadBalancerRule{{Path: String("/api"), TargetPort: Int(8080)}}}},
	})
	want := `{"domains":["example.com"],"listeners":[{"port":443,"protocol":"https","rules":[{"path":"/api","target_port":8080}],"sticky":true}],"name":"shop-lb"}`
	if err != nil || strings.TrimSpace(got.body) != want {
		t.Fatalf("%v, body: %s", err, got.body)
	}
	states := *lb.DomainStates
	if len(states) != 1 || states[0].Status != "waiting" || states[0].ExpiresAt != nil || !strings.Contains(StringValue(states[0].Detail), "A record") {
		t.Errorf("domain states: %+v", states)
	}
	if l := lb.Listeners[0]; *l.Protocol != https || !*l.Sticky || *(*l.Rules)[0].TargetPort != 8080 || *(*lb.TargetStates)[0].Rule != 1 {
		t.Errorf("listener: %+v", l)
	}

	// [] takes every domain away, so it must reach the API.
	srv, got = tagServer(t, http.StatusOK, testLBJSON)
	_, _, err = NewFromToken("test", SetBaseURL(srv.URL)).LoadBalancers.Update(context.Background(), testLBID, &UpdateLoadBalancerRequest{Domains: &[]string{}})
	if err != nil || strings.TrimSpace(got.body) != `{"domains":[]}` {
		t.Errorf("%v, body: %s", err, got.body)
	}
}

// Removing the backup gateway must reach the API: false is not "left out".
func TestLoadBalancersUpdateSize(t *testing.T) {
	srv, got := tagServer(t, http.StatusOK, testLBJSON)
	size := spec.LoadBalancerSizeLarge
	_, _, err := NewFromToken("test", SetBaseURL(srv.URL)).LoadBalancers.Update(context.Background(), testLBID, &UpdateLoadBalancerRequest{Size: &size, HaEnabled: Bool(false)})
	if err != nil || strings.TrimSpace(got.body) != `{"ha_enabled":false,"size":"large"}` {
		t.Errorf("%v, body: %s", err, got.body)
	}

	srv, _ = tagServer(t, http.StatusPaymentRequired, `{"error":"Payment required","message":"the balance and the card could not pay it"}`)
	_, _, err = NewFromToken("test", SetBaseURL(srv.URL)).LoadBalancers.Update(context.Background(), testLBID, &UpdateLoadBalancerRequest{Size: &size})
	var refused *ErrorResponse
	if !errors.As(err, &refused) || refused.StatusCode != http.StatusPaymentRequired || !strings.Contains(err.Error(), "could not pay") {
		t.Errorf("unpaid: %v", err)
	}
}

func TestLoadBalancersUpdateRemovesServers(t *testing.T) {
	srv, got := tagServer(t, http.StatusOK, testLBJSON)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	if _, _, err := client.LoadBalancers.Update(context.Background(), testLBID, &UpdateLoadBalancerRequest{Targets: &LoadBalancerTargets{}}); err != nil {
		t.Fatal(err)
	}
	if got.method != "PATCH" || got.path != "/api/v1/load-balancers/"+testLBID || strings.TrimSpace(got.body) != `{"targets":{}}` {
		t.Errorf("request: %+v", got)
	}
}

func TestLoadBalancersListAndPricing(t *testing.T) {
	srv, got := tagServer(t, http.StatusOK, `{"load_balancers":[`+testLBJSON+`]}`)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	vpc := uuid.MustParse(testVPCID)
	list, _, err := client.LoadBalancers.List(context.Background(), &LoadBalancerListOptions{VpcID: &vpc})
	if err != nil || len(list) != 1 || list[0].Name != "shop-lb" {
		t.Fatalf("list: %+v %v", list, err)
	}
	if got.query != "vpc_id="+testVPCID {
		t.Errorf("query: %s", got.query)
	}

	srv, _ = tagServer(t, http.StatusOK, `{"success":true,"pricing":`+testLBSmall+`,"plans":[`+testLBSmall+`,`+
		`{"id":3,"size":"small","ha_enabled":true,"memory_mb":1024,"vcpus":1,"price_per_hour":0.0274,"monthly_price":19.98,"yearly_price":239.76,"twenty_four_month_price":479.52,"max_connections":10000,"regions":["us-east"]}]}`)
	plans, _, err := NewFromToken("test", SetBaseURL(srv.URL)).Pricing.ListLoadBalancer(context.Background())
	if err != nil || len(plans) != 2 || plans[0].MonthlyPrice != 9.99 || plans[0].HaEnabled || !plans[1].HaEnabled || plans[1].Size != spec.LoadBalancerSizeSmall || len(plans[1].Regions) != 1 {
		t.Fatalf("plans: %+v %v", plans, err)
	}
}

func TestLoadBalancersDeleteAndErrors(t *testing.T) {
	srv, got := tagServer(t, http.StatusAccepted, `{"status":"deleting"}`)
	if _, err := NewFromToken("test", SetBaseURL(srv.URL)).LoadBalancers.Delete(context.Background(), testLBID); err != nil {
		t.Fatal(err)
	}
	if got.method != "DELETE" {
		t.Errorf("request: %+v", got)
	}

	srv, _ = tagServer(t, http.StatusBadRequest, `{"error":"invalid load balancer: port 445 is blocked on public addresses, choose another one","success":false}`)
	_, _, err := NewFromToken("test", SetBaseURL(srv.URL)).LoadBalancers.Create(context.Background(), &CreateLoadBalancerRequest{})
	var refused *ErrorResponse
	if !errors.As(err, &refused) || refused.StatusCode != 400 || !strings.Contains(refused.Message, "445") {
		t.Errorf("refusal: %v", err)
	}
	if _, _, err := NewFromToken("test", SetBaseURL(srv.URL)).LoadBalancers.Get(context.Background(), "not-an-id"); err == nil {
		t.Error("a bad id is refused before the call")
	}
	if spec.LoadBalancerHealthCheckTypeHTTP != "http" || spec.LoadBalancerListenerBalanceLeastconn != "leastconn" {
		t.Error("constants changed")
	}
}

// answers replies with each one in turn, then with the last.
func answers(t *testing.T, list ...string) *Client {
	t.Helper()
	old := loadBalancerPollInterval
	loadBalancerPollInterval = time.Millisecond
	i := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reply := list[min(i, len(list)-1)]
		i++
		w.Header().Set("Content-Type", "application/json")
		switch reply {
		case "gone":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"Not found"}`))
		case "down":
			w.WriteHeader(http.StatusBadGateway)
		default:
			_, _ = w.Write([]byte(strings.Replace(testLBJSON, `"creating","status_detail":""`, `"`+reply+`","status_detail":"no room"`, 1)))
		}
	}))
	t.Cleanup(func() { srv.Close(); loadBalancerPollInterval = old })
	return NewFromToken("test", SetBaseURL(srv.URL))
}

func TestLoadBalancersWait(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if lb, err := answers(t, "creating", "down", "updating", "active").LoadBalancers.WaitForActive(ctx, testLBID); err != nil || lb.Status != "active" {
		t.Errorf("active: %+v %v", lb, err)
	}
	if _, err := answers(t, "creating", "failed").LoadBalancers.WaitForActive(ctx, testLBID); err == nil || !strings.Contains(err.Error(), "no room") {
		t.Errorf("failed: %v", err)
	}
	if _, err := answers(t, "gone").LoadBalancers.WaitForActive(ctx, testLBID); err == nil {
		t.Error("one that is gone never gets active")
	}
	if err := answers(t, "deleting", "down", "gone").LoadBalancers.WaitForDeleted(ctx, testLBID); err != nil {
		t.Errorf("deleted: %v", err)
	}
	short, stop := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer stop()
	if err := answers(t, "deleting").LoadBalancers.WaitForDeleted(short, testLBID); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("timeout: %v", err)
	}
}

func TestLoadBalancersChangeIP(t *testing.T) {
	changing := strings.Replace(testLBJSON, `"status":"creating"`, `"status":"updating","public_ip_id":"`+testVPCID+`","public_ip_reserved":true,`+
		`"address_change":{"ip_id":"`+testVPCID+`","address":"203.0.113.42","old_address":"203.0.113.24","server_id":"`+testVMID+`",`+
		`"server_name":"web-01","server_gets":"new_address","step":"building","started_at":"2026-12-31T14:00:00Z"}`, 1)
	srv, got := tagServer(t, http.StatusAccepted, changing)
	client := NewFromToken("test", SetBaseURL(srv.URL))
	gets := spec.ChangeLoadBalancerIPRequestServerGets("none")
	lb, _, err := client.LoadBalancers.ChangeIP(context.Background(), testLBID, &ChangeLoadBalancerIPRequest{IPID: uuid.MustParse(testVPCID), ServerGets: &gets})
	if err != nil {
		t.Fatal(err)
	}
	if got.method != "POST" || got.path != "/api/v1/load-balancers/"+testLBID+"/ip" || strings.TrimSpace(got.body) != `{"ip_id":"`+testVPCID+`","server_gets":"none"}` {
		t.Errorf("request: %+v", got)
	}
	if c := lb.AddressChange; c == nil || *c.Step != "building" || StringValue(c.Address) != "203.0.113.42" || StringValue(c.ServerName) != "web-01" || !*lb.PublicIPReserved {
		t.Errorf("answer: %+v", lb)
	}
}

func TestLoadBalancersWaitForIP(t *testing.T) {
	was := loadBalancerPollInterval
	loadBalancerPollInterval = time.Millisecond
	t.Cleanup(func() { loadBalancerPollInterval = was })
	for _, c := range []struct{ end, want string }{
		{`"status":"active"`, ""},
		{`"status":"active","address_error":"It could not reach all of your servers."`, "keeps its address: It could not reach all of your servers."},
	} {
		asked := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			asked++
			now := c.end
			if asked == 1 { // the status says active already while the old gateway finishes
				now = `"status":"active","address_change":{"step":"cleaning"}`
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(strings.Replace(testLBJSON, `"status":"creating"`, now, 1)))
		}))
		_, err := NewFromToken("test", SetBaseURL(srv.URL)).LoadBalancers.WaitForIP(context.Background(), testLBID)
		srv.Close()
		if asked != 2 || (c.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: asked %d times, %v", c.end, asked, err)
		}
	}
}

func TestIPsKeep(t *testing.T) {
	srv, got := tagServer(t, http.StatusCreated, `{"success":true,"data":{"id":"`+testVPCID+`","ip_address":"203.0.113.24","type":"IPv4","status":"in-use","reserved":true,"region":"eu-central"}}`)
	client := NewFromToken("test", SetBaseURL(srv.URL), SetProjectID(testProjectID))
	ip, _, err := client.IPs.Keep(context.Background(), testVPCID)
	if err != nil {
		t.Fatal(err)
	}
	if got.method != "POST" || got.path != "/api/v1/ips/"+testVPCID+"/reserve" || got.project != testProjectID {
		t.Errorf("request: %+v", got)
	}
	if !ip.Reserved || ip.IPAddress != "203.0.113.24" || string(*ip.Region) != "eu-central" {
		t.Errorf("answer: %+v", ip)
	}
}
