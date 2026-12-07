package rest_test

import (
	"backend/internal/config"
	"backend/internal/repository"
	"backend/internal/rest"
	"backend/internal/service"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func dealFlowHandler(t *testing.T) http.Handler {
	t.Helper()
	databaseURL := os.Getenv("MARKET_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("set MARKET_TEST_DATABASE_URL to a PostgreSQL database where the test can create a schema")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	schema := "market_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	quotedSchema := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quotedSchema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+quotedSchema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	poolConfig.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	migrations, err := filepath.Glob("../repository/migrations/*.sql")
	if err != nil || len(migrations) == 0 {
		t.Fatalf("find migrations: %v (%v)", migrations, err)
	}
	for _, migration := range migrations {
		sql, err := os.ReadFile(migration)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(sql), "-- +goose Down")
		if _, err := pool.Exec(ctx, up); err != nil {
			t.Fatalf("apply %s: %v", migration, err)
		}
	}
	cfg := &config.Config{JWTSecret: "deal-flow-test-secret", AccessTokenTTL: time.Minute}
	return rest.NewServer(cfg, service.New(cfg, repository.New(pool))).Handler
}

type marketBody map[string]any

func marketRequest[T any](t *testing.T, server http.Handler, token, method, path string, body marketBody, status int) T {
	t.Helper()
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	server.ServeHTTP(response, req)
	if response.Code != status {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, response.Code, status, response.Body)
	}
	var result T
	if status < 300 && response.Body.Len() != 0 {
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
	}
	return result
}

type marketEntity struct {
	ID           string
	Status       string
	CustomerID   string
	FreelancerID string
	Source       string
	Amount       int
	Reviewed     bool
}

func TestDealFlows(t *testing.T) {
	server := dealFlowHandler(t)
	type account struct {
		AccessToken string
		User        marketEntity
	}
	signup := func(username string) account {
		return marketRequest[account](t, server, "", "POST", "/auth/signup", marketBody{
			"email": username + "@example.test", "password": "sample-password",
			"username": username, "displayName": username,
		}, 201)
	}
	customer, freelancer, outsider := signup("customer"), signup("freelancer"), signup("outsider")
	marketRequest[marketEntity](t, server, freelancer.AccessToken, "PUT", "/users/me/freelance-profile", marketBody{"bioShort": "Available for work"}, 200)
	listing := marketBody{"title": "Publication", "description": "Scope of work", "amount": 1000}
	offer := marketBody{"message": "I can do this", "amount": 1200}
	marketRequest[marketEntity](t, server, "", "POST", "/orders", listing, 401)
	order := marketRequest[marketEntity](t, server, customer.AccessToken, "POST", "/orders", listing, 201)
	orders := marketRequest[[]marketEntity](t, server, "", "GET", "/orders", nil, 200)
	if len(orders) != 1 || orders[0].ID != order.ID || orders[0].Status != "open" {
		t.Fatalf("public orders: %+v", orders)
	}
	offersPath := "/orders/" + order.ID + "/offers"
	marketRequest[marketEntity](t, server, customer.AccessToken, "POST", offersPath, offer, 403)
	proposal := marketRequest[marketEntity](t, server, freelancer.AccessToken, "POST", offersPath, offer, 201)
	marketRequest[marketEntity](t, server, freelancer.AccessToken, "POST", offersPath, offer, 409)
	rival := marketRequest[marketEntity](t, server, outsider.AccessToken, "POST", offersPath, offer, 201)
	visibleOffers := marketRequest[[]marketEntity](t, server, freelancer.AccessToken, "GET", offersPath, nil, 200)
	if len(visibleOffers) != 1 || visibleOffers[0].ID != proposal.ID {
		t.Fatalf("freelancer offers: %+v", visibleOffers)
	}
	acceptPath := "/offers/" + proposal.ID + "/accept"
	marketRequest[marketEntity](t, server, outsider.AccessToken, "POST", acceptPath, nil, 403)
	orderDeal := marketRequest[marketEntity](t, server, customer.AccessToken, "POST", acceptPath, nil, 201)
	marketRequest[marketEntity](t, server, customer.AccessToken, "POST", "/offers/"+rival.ID+"/accept", nil, 409)
	if orderDeal.Source != "order" || orderDeal.Amount != 1200 {
		t.Fatalf("order deal: %+v", orderDeal)
	}

	publishedService := marketRequest[marketEntity](t, server, freelancer.AccessToken, "POST", "/services", listing, 201)
	services := marketRequest[[]marketEntity](t, server, "", "GET", "/services", nil, 200)
	if len(services) != 1 || services[0].ID != publishedService.ID {
		t.Fatalf("public services: %+v", services)
	}
	buyPath := "/services/" + publishedService.ID + "/buy"
	marketRequest[marketEntity](t, server, freelancer.AccessToken, "POST", buyPath, nil, 403)
	serviceDeal := marketRequest[marketEntity](t, server, customer.AccessToken, "POST", buyPath, nil, 201)
	marketRequest[marketEntity](t, server, customer.AccessToken, "POST", buyPath, nil, 409)
	if serviceDeal.Source != "service" || serviceDeal.Amount != 1000 {
		t.Fatalf("service deal: %+v", serviceDeal)
	}
	outsiderDeals := marketRequest[[]marketEntity](t, server, outsider.AccessToken, "GET", "/deals", nil, 200)
	if len(outsiderDeals) != 0 {
		t.Fatalf("outsider deals: %+v", outsiderDeals)
	}

	marketRequest[marketEntity](t, server, customer.AccessToken, "POST", "/wallet/top-ups",
		marketBody{"amount": 3500, "requestId": uuid.NewString()}, 204)

	for _, deal := range []marketEntity{orderDeal, serviceDeal} {
		t.Run(deal.Source, func(t *testing.T) {
			if deal.Status != "pending" || deal.CustomerID != customer.User.ID || deal.FreelancerID != freelancer.User.ID {
				t.Fatalf("new deal: %+v", deal)
			}
			path := "/deals/" + deal.ID + "/"
			action := func(token, name string, status int) marketEntity {
				return marketRequest[marketEntity](t, server, token, "POST", path+name, nil, status)
			}
			review := func(token string, rating int, status int) {
				marketRequest[marketEntity](t, server, token, "POST", path+"review", marketBody{
					"rating": rating, "comment": "Work completed successfully",
				}, status)
			}
			review(customer.AccessToken, 5, 409)
			action(freelancer.AccessToken, "fund", 403)
			action(freelancer.AccessToken, "deliver", 409)
			for _, step := range []struct{ token, action, status string }{
				{customer.AccessToken, "fund", "funded"},
				{freelancer.AccessToken, "deliver", "delivered"},
				{customer.AccessToken, "release", "released"},
			} {
				if updated := action(step.token, step.action, 200); updated.Status != step.status {
					t.Fatalf("%s returned %+v", step.action, updated)
				}
				action(step.token, step.action, 409)
			}
			review(customer.AccessToken, 6, 400)
			review(customer.AccessToken, 5, 200)
			review(customer.AccessToken, 5, 409)
			review(freelancer.AccessToken, 4, 200)
		})
	}
	balance := marketRequest[struct{ Available, Reserved int }](t, server, freelancer.AccessToken, "GET", "/wallet", nil, 200)
	if balance.Available != 2200 || balance.Reserved != 0 {
		t.Fatalf("freelancer balance: %+v", balance)
	}
	inbox := marketRequest[struct {
		Items []struct{ Kind, TargetID string }
	}](t, server, customer.AccessToken, "GET", "/notifications", nil, 200)
	found := false
	for _, notification := range inbox.Items {
		if notification.Kind == "new_offer" && notification.TargetID == order.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("order response notification missing: %+v", inbox)
	}
	for _, participant := range []struct {
		account
		average int
	}{{customer, 4}, {freelancer, 5}} {
		deals := marketRequest[[]marketEntity](t, server, participant.AccessToken, "GET", "/deals", nil, 200)
		if len(deals) != 2 || !deals[0].Reviewed || !deals[1].Reviewed {
			t.Fatalf("reviewed deals: %+v", deals)
		}
		rating := marketRequest[struct {
			Average float64
			Count   int
			Reviews []json.RawMessage
		}](t, server, "", "GET", "/users/"+participant.User.ID+"/rating", nil, 200)
		if rating.Average != float64(participant.average) || rating.Count != 2 || len(rating.Reviews) != 2 {
			t.Fatalf("public rating: %+v", rating)
		}
	}

	customerProfile := marketRequest[struct {
		ClientRatingAvg   float64
		ClientRatingCount int
	}](t, server, "", "GET", "/users/"+customer.User.ID, nil, 200)
	if customerProfile.ClientRatingAvg != 4 || customerProfile.ClientRatingCount != 2 {
		t.Fatalf("customer profile rating: %+v", customerProfile)
	}
	freelancerProfile := marketRequest[struct {
		ClientRatingCount int
		FreelanceProfile  *struct {
			RatingAvg       float64
			RatingCount     int
			OrdersCompleted int
		}
	}](t, server, "", "GET", "/users/"+freelancer.User.ID+"?withFreelanceProfile=true", nil, 200)
	profile := freelancerProfile.FreelanceProfile
	if freelancerProfile.ClientRatingCount != 0 || profile == nil || profile.RatingAvg != 5 || profile.RatingCount != 2 || profile.OrdersCompleted != 2 {
		t.Fatalf("freelancer profile rating: %+v, freelance details: %+v", freelancerProfile, profile)
	}
}
