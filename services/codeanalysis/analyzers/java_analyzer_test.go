package analyzers

import (
	"context"
	"testing"
)

func TestJavaSpringController(t *testing.T) {
	src := `package com.example.orders;

import org.springframework.web.bind.annotation.*;

@RestController
public class OrderController {

    @GetMapping("/orders")
    public String listOrders() { return "[]"; }

    @PostMapping("/orders")
    public String createOrder() { return "{}"; }
}
`
	a := &JavaAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "src/main/java/com/example/orders/OrderController.java", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}

	if len(res.Components) != 1 {
		t.Fatalf("expected 1 component, got %d", len(res.Components))
	}
	c := res.Components[0]
	if c.Type != "controller" || c.Framework != "Spring Boot" {
		t.Errorf("expected controller/Spring Boot, got %s/%s", c.Type, c.Framework)
	}

	if len(res.APIEndpoints) != 2 {
		t.Fatalf("expected 2 endpoints, got %d", len(res.APIEndpoints))
	}
	if res.APIEndpoints[0].Path != "/orders" {
		t.Errorf("expected /orders, got %s", res.APIEndpoints[0].Path)
	}
	if res.APIEndpoints[0].Method != "GET" {
		t.Errorf("expected GET, got %s", res.APIEndpoints[0].Method)
	}
	if res.APIEndpoints[1].Method != "POST" {
		t.Errorf("expected POST, got %s", res.APIEndpoints[1].Method)
	}
}

func TestJavaServiceComponent(t *testing.T) {
	src := `package com.example;

import org.springframework.stereotype.Service;

@Service
public class OrderService {
    private final PaymentClient paymentClient;
}
`
	a := &JavaAnalyzer{}
	res, err := a.Analyze(context.Background(), nil, []FileContent{{
		Path: "OrderService.java", Content: []byte(src),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Components) != 1 {
		t.Fatalf("expected 1 component, got %d", len(res.Components))
	}
	if res.Components[0].Type != "service" {
		t.Errorf("expected service, got %s", res.Components[0].Type)
	}
}
