package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func (suite *IntegrationTestSuite) TestOrderCreationFlow() {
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

	// Add item to cart first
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

	// Create order from cart
	orderData := map[string]interface{}{
		"shipping_address": "123 Test Street, Test City, Test Country",
	}

	jsonData, err = json.Marshal(orderData)
	suite.Require().NoError(err)

	req, err = http.NewRequest("POST", suite.GetServerURL()+"/api/v1/orders", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusCreated, resp.StatusCode)

	var orderResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&orderResp)
	suite.Require().NoError(err)

	suite.Assert().Contains(orderResp, "id")
	suite.Assert().Contains(orderResp, "total_amount")
	suite.Assert().Contains(orderResp, "status")
	suite.Assert().Equal("pending", orderResp["status"])

	orderID := orderResp["id"].(string)

	// Verify order was created in database
	req, err = http.NewRequest("GET", suite.GetServerURL()+"/api/v1/orders/"+orderID, nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var getOrderResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&getOrderResp)
	suite.Require().NoError(err)

	suite.Assert().Equal(orderID, getOrderResp["id"])
	suite.Assert().Equal("123 Test Street, Test City, Test Country", getOrderResp["shipping_address"])
	suite.Assert().Contains(getOrderResp, "items")

	items := getOrderResp["items"].([]interface{})
	suite.Assert().Equal(1, len(items))

	item := items[0].(map[string]interface{})
	suite.Assert().Equal(suite.testProduct.ID.String(), item["product_id"])
	suite.Assert().Equal(float64(2), item["quantity"])
}

func (suite *IntegrationTestSuite) TestGetUserOrders() {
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

	// Get orders (should be empty initially)
	req, err := http.NewRequest("GET", suite.GetServerURL()+"/api/v1/orders", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	client := &http.Client{}
	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var ordersResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&ordersResp)
	suite.Require().NoError(err)

	suite.Assert().Contains(ordersResp, "orders")
	orders := ordersResp["orders"].([]interface{})
	suite.Assert().Equal(0, len(orders))
}

func (suite *IntegrationTestSuite) TestCreateOrderWithEmptyCart() {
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

	// Try to create order with empty cart
	orderData := map[string]interface{}{
		"shipping_address": "123 Test Street, Test City, Test Country",
	}

	jsonData, err = json.Marshal(orderData)
	suite.Require().NoError(err)

	req, err := http.NewRequest("POST", suite.GetServerURL()+"/api/v1/orders", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	client := &http.Client{}
	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusBadRequest, resp.StatusCode)
}

func (suite *IntegrationTestSuite) TestPaymentFlow() {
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

	// Add item to cart and create order
	addItemData := map[string]interface{}{
		"product_id": suite.testProduct.ID.String(),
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

	// Create order
	orderData := map[string]interface{}{
		"shipping_address": "123 Test Street, Test City, Test Country",
	}

	jsonData, err = json.Marshal(orderData)
	suite.Require().NoError(err)

	req, err = http.NewRequest("POST", suite.GetServerURL()+"/api/v1/orders", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	var orderResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&orderResp)
	suite.Require().NoError(err)

	orderID := orderResp["id"].(string)

	// Process payment
	paymentData := map[string]interface{}{
		"order_id":       orderID,
		"payment_method": "credit_card",
		"amount":         orderResp["total_amount"],
	}

	jsonData, err = json.Marshal(paymentData)
	suite.Require().NoError(err)

	req, err = http.NewRequest("POST", suite.GetServerURL()+"/api/v1/payments", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusCreated, resp.StatusCode)

	var paymentResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&paymentResp)
	suite.Require().NoError(err)

	suite.Assert().Contains(paymentResp, "id")
	suite.Assert().Contains(paymentResp, "status")
	suite.Assert().Equal("completed", paymentResp["status"])

	paymentID := paymentResp["id"].(string)

	// Verify payment was created
	req, err = http.NewRequest("GET", suite.GetServerURL()+"/api/v1/payments/"+paymentID, nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var getPaymentResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&getPaymentResp)
	suite.Require().NoError(err)

	suite.Assert().Equal(paymentID, getPaymentResp["id"])
	suite.Assert().Equal(orderID, getPaymentResp["order_id"])
	suite.Assert().Equal("completed", getPaymentResp["status"])
}

func (suite *IntegrationTestSuite) TestAdminOrderManagement() {
	suite.SetupBasicTestData()

	// Login as admin
	loginData := map[string]string{
		"email":    "admin@test.com",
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

	adminToken := loginResp["token"].(string)

	// Login as user and create an order
	userLoginData := map[string]string{
		"email":    "user@test.com",
		"password": "password123",
	}

	jsonData, err = json.Marshal(userLoginData)
	suite.Require().NoError(err)

	resp, err = http.Post(
		suite.GetServerURL()+"/api/v1/auth/login",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	var userLoginResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&userLoginResp)
	suite.Require().NoError(err)

	userToken := userLoginResp["token"].(string)

	// Add item to cart and create order as user
	addItemData := map[string]interface{}{
		"product_id": suite.testProduct.ID.String(),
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

	orderData := map[string]interface{}{
		"shipping_address": "123 Test Street, Test City, Test Country",
	}

	jsonData, err = json.Marshal(orderData)
	suite.Require().NoError(err)

	req, err = http.NewRequest("POST", suite.GetServerURL()+"/api/v1/orders", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	var orderResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&orderResp)
	suite.Require().NoError(err)

	orderID := orderResp["id"].(string)

	// Admin updates order status
	updateStatusData := map[string]interface{}{
		"status": "shipped",
	}

	jsonData, err = json.Marshal(updateStatusData)
	suite.Require().NoError(err)

	req, err = http.NewRequest("PUT", suite.GetServerURL()+"/api/v1/orders/"+orderID+"/status", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	// Verify status was updated
	req, err = http.NewRequest("GET", suite.GetServerURL()+"/api/v1/orders/"+orderID, nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	var getOrderResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&getOrderResp)
	suite.Require().NoError(err)

	suite.Assert().Equal("shipped", getOrderResp["status"])
}

func (suite *IntegrationTestSuite) TestOrderRequiresAuthentication() {
	// Try to create order without authentication
	orderData := map[string]interface{}{
		"shipping_address": "123 Test Street",
	}

	jsonData, err := json.Marshal(orderData)
	suite.Require().NoError(err)

	resp, err := http.Post(
		suite.GetServerURL()+"/api/v1/orders",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusUnauthorized, resp.StatusCode)

	// Try to get orders without authentication
	resp, err = http.Get(suite.GetServerURL() + "/api/v1/orders")
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusUnauthorized, resp.StatusCode)
}