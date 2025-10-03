package integration

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
)

func (suite *IntegrationTestSuite) TestUserRegistrationAndLogin() {
	// Test user registration
	registerData := map[string]string{
		"email":     "newuser@test.com",
		"password":  "password123",
		"full_name": "New User",
	}

	jsonData, err := json.Marshal(registerData)
	suite.Require().NoError(err)

	resp, err := http.Post(
		suite.GetServerURL()+"/api/v1/auth/register",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusCreated, resp.StatusCode)

	var registerResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&registerResp)
	suite.Require().NoError(err)

	// Verify response contains token and user info
	suite.Assert().Contains(registerResp, "token")
	suite.Assert().Contains(registerResp, "user")

	userInfo := registerResp["user"].(map[string]interface{})
	suite.Assert().Equal("newuser@test.com", userInfo["email"])
	suite.Assert().Equal("New User", userInfo["full_name"])
	suite.Assert().Equal("customer", userInfo["role"])

	// Verify user was created in database
	var user models.User
	err = suite.db.Where("email = ?", "newuser@test.com").First(&user).Error
	suite.Require().NoError(err)
	suite.Assert().Equal("newuser@test.com", user.Email)
	suite.Assert().Equal("New User", user.FullName)
	suite.Assert().Equal(models.RoleCustomer, user.Role)

	// Test login with the registered user
	loginData := map[string]string{
		"email":    "newuser@test.com",
		"password": "password123",
	}

	jsonData, err = json.Marshal(loginData)
	suite.Require().NoError(err)

	resp, err = http.Post(
		suite.GetServerURL()+"/api/v1/auth/login",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var loginResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&loginResp)
	suite.Require().NoError(err)

	// Verify login response
	suite.Assert().Contains(loginResp, "token")
	suite.Assert().Contains(loginResp, "user")

	token := loginResp["token"].(string)
	suite.Assert().NotEmpty(token)
}

func (suite *IntegrationTestSuite) TestLoginWithInvalidCredentials() {
	// Test login with non-existent user
	loginData := map[string]string{
		"email":    "nonexistent@test.com",
		"password": "password123",
	}

	jsonData, err := json.Marshal(loginData)
	suite.Require().NoError(err)

	resp, err := http.Post(
		suite.GetServerURL()+"/api/v1/auth/login",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusUnauthorized, resp.StatusCode)

	// Test login with wrong password
	suite.SetupBasicTestData()

	loginData = map[string]string{
		"email":    "user@test.com",
		"password": "wrongpassword",
	}

	jsonData, err = json.Marshal(loginData)
	suite.Require().NoError(err)

	resp, err = http.Post(
		suite.GetServerURL()+"/api/v1/auth/login",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusUnauthorized, resp.StatusCode)
}

func (suite *IntegrationTestSuite) TestGetUserProfile() {
	suite.SetupBasicTestData()

	// Login to get token
	loginData := map[string]string{
		"email":    "user@test.com",
		"password": "password123",
	}

	jsonData, err := json.Marshal(loginData)
	suite.Require().NoError(err)

	resp, err := http.Post(
		suite.GetServerURL()+"/api/v1/auth/login",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	var loginResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&loginResp)
	suite.Require().NoError(err)

	token := loginResp["token"].(string)

	// Get user profile
	req, err := http.NewRequest("GET", suite.GetServerURL()+"/api/v1/auth/profile", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var profileResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&profileResp)
	suite.Require().NoError(err)

	suite.Assert().Equal("user@test.com", profileResp["email"])
	suite.Assert().Equal("Test User", profileResp["full_name"])
	suite.Assert().Equal("customer", profileResp["role"])
}

func (suite *IntegrationTestSuite) TestUnauthorizedAccess() {
	// Try to access protected endpoint without token
	resp, err := http.Get(suite.GetServerURL() + "/api/v1/auth/profile")
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusUnauthorized, resp.StatusCode)

	// Try to access protected endpoint with invalid token
	req, err := http.NewRequest("GET", suite.GetServerURL()+"/api/v1/auth/profile", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer invalid-token")

	client := &http.Client{}
	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusUnauthorized, resp.StatusCode)
}