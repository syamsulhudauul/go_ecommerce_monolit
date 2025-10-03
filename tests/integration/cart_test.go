package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func (suite *IntegrationTestSuite) TestCartOperations() {
	suite.SetupBasicTestData()

	// Login as user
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

	userToken := loginResp["token"].(string)

	// Test getting empty cart
	req, err := http.NewRequest("GET", suite.GetServerURL()+"/api/v1/cart", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	client := &http.Client{}
	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var cartResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&cartResp)
	suite.Require().NoError(err)

	suite.Assert().Contains(cartResp, "items")
	items := cartResp["items"].([]interface{})
	suite.Assert().Equal(0, len(items))

	// Test adding item to cart
	addItemData := map[string]interface{}{
		"product_id": suite.testProduct.ID.String(),
		"quantity":   2,
	}

	jsonData, err = json.Marshal(addItemData)
	suite.Require().NoError(err)

	req, err = http.NewRequest("POST", suite.GetServerURL()+"/api/v1/cart/items", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusCreated, resp.StatusCode)

	// Verify item was added to cart
	req, err = http.NewRequest("GET", suite.GetServerURL()+"/api/v1/cart", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&cartResp)
	suite.Require().NoError(err)

	items = cartResp["items"].([]interface{})
	suite.Assert().Equal(1, len(items))

	item := items[0].(map[string]interface{})
	suite.Assert().Equal(suite.testProduct.ID.String(), item["product_id"])
	suite.Assert().Equal(float64(2), item["quantity"])

	cartItemID := item["id"].(string)

	// Test updating cart item quantity
	updateItemData := map[string]interface{}{
		"quantity": 3,
	}

	jsonData, err = json.Marshal(updateItemData)
	suite.Require().NoError(err)

	req, err = http.NewRequest("PUT", suite.GetServerURL()+"/api/v1/cart/items/"+cartItemID, bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	// Verify quantity was updated
	req, err = http.NewRequest("GET", suite.GetServerURL()+"/api/v1/cart", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&cartResp)
	suite.Require().NoError(err)

	items = cartResp["items"].([]interface{})
	item = items[0].(map[string]interface{})
	suite.Assert().Equal(float64(3), item["quantity"])

	// Test removing item from cart
	req, err = http.NewRequest("DELETE", suite.GetServerURL()+"/api/v1/cart/items/"+cartItemID, nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	// Verify item was removed
	req, err = http.NewRequest("GET", suite.GetServerURL()+"/api/v1/cart", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&cartResp)
	suite.Require().NoError(err)

	items = cartResp["items"].([]interface{})
	suite.Assert().Equal(0, len(items))
}

func (suite *IntegrationTestSuite) TestCartClearOperation() {
	suite.SetupBasicTestData()

	// Login as user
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

	userToken := loginResp["token"].(string)

	// Add multiple items to cart
	addItemData := map[string]interface{}{
		"product_id": suite.testProduct.ID.String(),
		"quantity":   2,
	}

	jsonData, err = json.Marshal(addItemData)
	suite.Require().NoError(err)

	req, err := http.NewRequest("POST", suite.GetServerURL()+"/api/v1/cart/items", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	client := &http.Client{}
	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusCreated, resp.StatusCode)

	// Clear cart
	req, err = http.NewRequest("DELETE", suite.GetServerURL()+"/api/v1/cart", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	// Verify cart is empty
	req, err = http.NewRequest("GET", suite.GetServerURL()+"/api/v1/cart", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	var cartResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&cartResp)
	suite.Require().NoError(err)

	items := cartResp["items"].([]interface{})
	suite.Assert().Equal(0, len(items))
}

func (suite *IntegrationTestSuite) TestAddInvalidProductToCart() {
	suite.SetupBasicTestData()

	// Login as user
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

	userToken := loginResp["token"].(string)

	// Try to add non-existent product to cart
	addItemData := map[string]interface{}{
		"product_id": "00000000-0000-0000-0000-000000000000",
		"quantity":   1,
	}

	jsonData, err = json.Marshal(addItemData)
	suite.Require().NoError(err)

	req, err := http.NewRequest("POST", suite.GetServerURL()+"/api/v1/cart/items", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	client := &http.Client{}
	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusNotFound, resp.StatusCode)
}

func (suite *IntegrationTestSuite) TestCartRequiresAuthentication() {
	// Try to access cart without authentication
	resp, err := http.Get(suite.GetServerURL() + "/api/v1/cart")
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusUnauthorized, resp.StatusCode)

	// Try to add item to cart without authentication
	addItemData := map[string]interface{}{
		"product_id": "some-id",
		"quantity":   1,
	}

	jsonData, err := json.Marshal(addItemData)
	suite.Require().NoError(err)

	resp, err = http.Post(
		suite.GetServerURL()+"/api/v1/cart/items",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusUnauthorized, resp.StatusCode)
}