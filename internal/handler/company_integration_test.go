//go:build integration

package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xm-company-service/internal/auth"
	"github.com/xm-company-service/internal/domain"
	"github.com/xm-company-service/internal/handler"
	"github.com/xm-company-service/internal/kafka"
	"github.com/xm-company-service/internal/repository"
	"github.com/xm-company-service/internal/service"
)

func setupTestServer(t *testing.T) (*httptest.Server, func()) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/companydb_test?sslmode=disable"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	require.NoError(t, err)

	err = pool.Ping(ctx)
	require.NoError(t, err)

	repo := repository.NewPostgresRepository(pool)
	err = repo.Migrate(ctx)
	require.NoError(t, err)

	_, err = pool.Exec(ctx, "DELETE FROM companies")
	require.NoError(t, err)

	producer := kafka.NewNoopProducer()
	jwtManager := auth.NewJWTManager("test-secret")
	svc := service.NewCompanyService(repo, producer)
	companyHandler := handler.NewCompanyHandler(svc)
	authHandler := handler.NewAuthHandler(jwtManager)
	router := handler.NewRouter(companyHandler, authHandler, jwtManager)

	ts := httptest.NewServer(router)

	cleanup := func() {
		ts.Close()
		pool.Close()
	}
	return ts, cleanup
}

func getAuthToken(t *testing.T, baseURL string) string {
	t.Helper()

	body := `{"username":"testuser","password":"testpass"}`
	resp, err := http.Post(baseURL+"/auth/login", "application/json", bytes.NewBufferString(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]string
	err = json.NewDecoder(resp.Body).Decode(&result)
	require.NoError(t, err)
	return result["token"]
}

func authRequest(method, url, token string, body []byte) (*http.Request, error) {
	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req, nil
}

func TestHealthEndpoint(t *testing.T) {
	ts, cleanup := setupTestServer(t)
	defer cleanup()

	resp, err := http.Get(ts.URL + "/health")
	require.NoError(t, err)
	defer resp.Body.Close()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCreateCompany(t *testing.T) {
	ts, cleanup := setupTestServer(t)
	defer cleanup()

	token := getAuthToken(t, ts.URL)

	t.Run("success", func(t *testing.T) {
		input := domain.CreateCompanyInput{
			Name:              "TestCorp",
			Description:       "A test company",
			AmountOfEmployees: 100,
			Registered:        true,
			Type:              domain.Corporations,
		}
		body, _ := json.Marshal(input)

		req, err := authRequest(http.MethodPost, ts.URL+"/companies/", token, body)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var company domain.Company
		err = json.NewDecoder(resp.Body).Decode(&company)
		require.NoError(t, err)
		assert.Equal(t, "TestCorp", company.Name)
		assert.Equal(t, 100, company.AmountOfEmployees)
		assert.True(t, company.Registered)
		assert.Equal(t, domain.Corporations, company.Type)
	})

	t.Run("duplicate name", func(t *testing.T) {
		input := domain.CreateCompanyInput{
			Name:              "TestCorp",
			AmountOfEmployees: 50,
			Registered:        false,
			Type:              domain.NonProfit,
		}
		body, _ := json.Marshal(input)

		req, err := authRequest(http.MethodPost, ts.URL+"/companies/", token, body)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusConflict, resp.StatusCode)
	})

	t.Run("name too long", func(t *testing.T) {
		input := domain.CreateCompanyInput{
			Name:              "ThisNameIsTooLong",
			AmountOfEmployees: 10,
			Registered:        true,
			Type:              domain.Cooperative,
		}
		body, _ := json.Marshal(input)

		req, err := authRequest(http.MethodPost, ts.URL+"/companies/", token, body)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("unauthorized", func(t *testing.T) {
		input := domain.CreateCompanyInput{
			Name:              "NoCreds",
			AmountOfEmployees: 1,
			Registered:        true,
			Type:              domain.Corporations,
		}
		body, _ := json.Marshal(input)

		resp, err := http.Post(ts.URL+"/companies/", "application/json", bytes.NewBuffer(body))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid type", func(t *testing.T) {
		input := map[string]interface{}{
			"name":                "BadType",
			"amount_of_employees": 5,
			"registered":          true,
			"type":                "InvalidType",
		}
		body, _ := json.Marshal(input)

		req, err := authRequest(http.MethodPost, ts.URL+"/companies/", token, body)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestGetCompany(t *testing.T) {
	ts, cleanup := setupTestServer(t)
	defer cleanup()

	token := getAuthToken(t, ts.URL)

	input := domain.CreateCompanyInput{
		Name:              "GetCorp",
		Description:       "Get test",
		AmountOfEmployees: 42,
		Registered:        true,
		Type:              domain.SoleProprietorship,
	}
	body, _ := json.Marshal(input)
	req, _ := authRequest(http.MethodPost, ts.URL+"/companies/", token, body)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	var created domain.Company
	err = json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	require.NoError(t, err)

	t.Run("success", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/companies/" + created.ID.String())
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var company domain.Company
		err = json.NewDecoder(resp.Body).Decode(&company)
		require.NoError(t, err)
		assert.Equal(t, created.ID, company.ID)
		assert.Equal(t, "GetCorp", company.Name)
	})

	t.Run("not found", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/companies/00000000-0000-0000-0000-000000000000")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("invalid uuid", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/companies/not-a-uuid")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestPatchCompany(t *testing.T) {
	ts, cleanup := setupTestServer(t)
	defer cleanup()

	token := getAuthToken(t, ts.URL)

	input := domain.CreateCompanyInput{
		Name:              "PatchCorp",
		Description:       "Before patch",
		AmountOfEmployees: 10,
		Registered:        false,
		Type:              domain.NonProfit,
	}
	body, _ := json.Marshal(input)
	req, _ := authRequest(http.MethodPost, ts.URL+"/companies/", token, body)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	var created domain.Company
	err = json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	require.NoError(t, err)

	t.Run("success", func(t *testing.T) {
		newDesc := "After patch"
		newEmployees := 200
		patchInput := domain.PatchCompanyInput{
			Description:       &newDesc,
			AmountOfEmployees: &newEmployees,
		}
		body, _ := json.Marshal(patchInput)

		req, err := authRequest(http.MethodPatch, ts.URL+"/companies/"+created.ID.String(), token, body)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var company domain.Company
		err = json.NewDecoder(resp.Body).Decode(&company)
		require.NoError(t, err)
		assert.Equal(t, "After patch", company.Description)
		assert.Equal(t, 200, company.AmountOfEmployees)
		assert.Equal(t, "PatchCorp", company.Name)
	})

	t.Run("unauthorized", func(t *testing.T) {
		newDesc := "Unauthorized"
		patchInput := domain.PatchCompanyInput{Description: &newDesc}
		body, _ := json.Marshal(patchInput)

		req, err := http.NewRequest(http.MethodPatch, ts.URL+"/companies/"+created.ID.String(), bytes.NewBuffer(body))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}

func TestDeleteCompany(t *testing.T) {
	ts, cleanup := setupTestServer(t)
	defer cleanup()

	token := getAuthToken(t, ts.URL)

	input := domain.CreateCompanyInput{
		Name:              "DelCorp",
		AmountOfEmployees: 5,
		Registered:        true,
		Type:              domain.Cooperative,
	}
	body, _ := json.Marshal(input)
	req, _ := authRequest(http.MethodPost, ts.URL+"/companies/", token, body)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)

	var created domain.Company
	err = json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	require.NoError(t, err)

	t.Run("success", func(t *testing.T) {
		req, err := authRequest(http.MethodDelete, ts.URL+"/companies/"+created.ID.String(), token, nil)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNoContent, resp.StatusCode)

		getResp, err := http.Get(ts.URL + "/companies/" + created.ID.String())
		require.NoError(t, err)
		defer getResp.Body.Close()
		assert.Equal(t, http.StatusNotFound, getResp.StatusCode)
	})

	t.Run("not found", func(t *testing.T) {
		req, err := authRequest(http.MethodDelete, ts.URL+"/companies/00000000-0000-0000-0000-000000000000", token, nil)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("unauthorized", func(t *testing.T) {
		req, err := http.NewRequest(http.MethodDelete, ts.URL+"/companies/"+created.ID.String(), nil)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})
}

func TestFullCRUDWorkflow(t *testing.T) {
	ts, cleanup := setupTestServer(t)
	defer cleanup()

	token := getAuthToken(t, ts.URL)

	// Create
	createInput := domain.CreateCompanyInput{
		Name:              "WorkflowCorp",
		Description:       "Full workflow test",
		AmountOfEmployees: 500,
		Registered:        true,
		Type:              domain.Corporations,
	}
	body, _ := json.Marshal(createInput)
	req, _ := authRequest(http.MethodPost, ts.URL+"/companies/", token, body)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var company domain.Company
	err = json.NewDecoder(resp.Body).Decode(&company)
	resp.Body.Close()
	require.NoError(t, err)
	companyURL := fmt.Sprintf("%s/companies/%s", ts.URL, company.ID)

	// Get
	resp, err = http.Get(companyURL)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()

	// Patch
	newName := "UpdatedCorp"
	patchBody, _ := json.Marshal(domain.PatchCompanyInput{Name: &newName})
	req, _ = authRequest(http.MethodPatch, companyURL, token, patchBody)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var patched domain.Company
	err = json.NewDecoder(resp.Body).Decode(&patched)
	resp.Body.Close()
	require.NoError(t, err)
	assert.Equal(t, "UpdatedCorp", patched.Name)
	assert.Equal(t, 500, patched.AmountOfEmployees)

	// Delete
	req, _ = authRequest(http.MethodDelete, companyURL, token, nil)
	resp, err = http.DefaultClient.Do(req)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode)
	resp.Body.Close()

	// Verify deleted
	resp, err = http.Get(companyURL)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()
}
