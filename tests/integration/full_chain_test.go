package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// TestFullEcommerceFlow tests the complete e-commerce flow:
// 1. User registration
// 2. User login
// 3. Browse products
// 4. Add products to cart
// 5. Update cart
// 6. Create order
// 7. Process payment
// 8. Admin manages order status
func (suite *IntegrationTestSuite) TestFullEcommerceFlow() {
	suite.SetupBasicTestData()

	client := &http.Client{}

	// Step 1: Register a new user
	registerData := map[string]string{
		"email":     "newuser@test.com",
		"password":  "password123",
		"full_name": "New Test User",
		"phone":     "+1234567890",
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

	// Step 2: Login with the new user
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

	userToken := loginResp["token"].(string)
	suite.Assert().NotEmpty(userToken)

	// Step 3: Browse products
	resp, err = http.Get(suite.GetServerURL() + "/api/v1/products")
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var productsResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&productsResp)
	suite.Require().NoError(err)

	products := productsResp["products"].([]interface{})
	suite.Assert().GreaterOrEqual(len(products), 1)

	// Get specific product details
	resp, err = http.Get(suite.GetServerURL() + "/api/v1/products/" + suite.testProduct.ID.String())
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	// Step 4: Add product to cart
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

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusCreated, resp.StatusCode)

	// Verify cart contents
	req, err = http.NewRequest("GET", suite.GetServerURL()+"/api/v1/cart", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var cartResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&cartResp)
	suite.Require().NoError(err)

	items := cartResp["items"].([]interface{})
	suite.Assert().Equal(1, len(items))

	item := items[0].(map[string]interface{})
	cartItemID := item["id"].(string)
	suite.Assert().Equal(suite.testProduct.ID.String(), item["product_id"])
	suite.Assert().Equal(float64(2), item["quantity"])

	// Step 5: Update cart quantity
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

	// Verify updated quantity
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

	// Step 6: Create order from cart
	orderData := map[string]interface{}{
		"shipping_address": "123 Main Street, Test City, Test Country, 12345",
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

	orderID := orderResp["id"].(string)
	totalAmount := orderResp["total_amount"]
	suite.Assert().NotEmpty(orderID)
	suite.Assert().Equal("pending", orderResp["status"])
	suite.Assert().Greater(totalAmount, float64(0))

	// Verify cart is cleared after order creation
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

	// Step 7: Process payment
	paymentData := map[string]interface{}{
		"order_id":       orderID,
		"payment_method": "credit_card",
		"amount":         totalAmount,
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

	paymentID := paymentResp["id"].(string)
	suite.Assert().NotEmpty(paymentID)
	suite.Assert().Equal("completed", paymentResp["status"])

	// Verify payment details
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

	// Step 8: Admin manages order status
	// Login as admin
	adminLoginData := map[string]string{
		"email":    "admin@test.com",
		"password": "password123",
	}

	jsonData, err = json.Marshal(adminLoginData)
	suite.Require().NoError(err)

	resp, err = http.Post(
		suite.GetServerURL()+"/api/v1/auth/login",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var adminLoginResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&adminLoginResp)
	suite.Require().NoError(err)

	adminToken := adminLoginResp["token"].(string)

	// Update order status to "processing"
	updateStatusData := map[string]interface{}{
		"status": "processing",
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

	// Update order status to "shipped"
	updateStatusData["status"] = "shipped"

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

	// Verify final order status
	req, err = http.NewRequest("GET", suite.GetServerURL()+"/api/v1/orders/"+orderID, nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var finalOrderResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&finalOrderResp)
	suite.Require().NoError(err)

	suite.Assert().Equal("shipped", finalOrderResp["status"])

	// Verify user can see their orders
	req, err = http.NewRequest("GET", suite.GetServerURL()+"/api/v1/orders", nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+userToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var userOrdersResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&userOrdersResp)
	suite.Require().NoError(err)

	userOrders := userOrdersResp["orders"].([]interface{})
	suite.Assert().Equal(1, len(userOrders))

	userOrder := userOrders[0].(map[string]interface{})
	suite.Assert().Equal(orderID, userOrder["id"])
	suite.Assert().Equal("shipped", userOrder["status"])
}

// TestMultipleUsersScenario tests concurrent operations by multiple users
func (suite *IntegrationTestSuite) TestMultipleUsersScenario() {
	suite.SetupBasicTestData()

	client := &http.Client{}

	// Register and login two different users
	users := []map[string]string{
		{
			"email":     "user1@test.com",
			"password":  "password123",
			"full_name": "User One",
			"phone":     "+1111111111",
		},
		{
			"email":     "user2@test.com",
			"password":  "password123",
			"full_name": "User Two",
			"phone":     "+2222222222",
		},
	}

	var userTokens []string

	for _, userData := range users {
		// Register user
		jsonData, err := json.Marshal(userData)
		suite.Require().NoError(err)

		resp, err := http.Post(
			suite.GetServerURL()+"/api/v1/auth/register",
			"application/json",
			bytes.NewBuffer(jsonData),
		)
		suite.Require().NoError(err)
		defer resp.Body.Close()

		suite.Assert().Equal(http.StatusCreated, resp.StatusCode)

		// Login user
		loginData := map[string]string{
			"email":    userData["email"],
			"password": userData["password"],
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

		var loginResp map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&loginResp)
		suite.Require().NoError(err)

		userTokens = append(userTokens, loginResp["token"].(string))
	}

	// Both users add the same product to their carts
	for i, token := range userTokens {
		addItemData := map[string]interface{}{
			"product_id": suite.testProduct.ID.String(),
			"quantity":   i + 1, // Different quantities
		}

		jsonData, err := json.Marshal(addItemData)
		suite.Require().NoError(err)

		req, err := http.NewRequest("POST", suite.GetServerURL()+"/api/v1/cart/items", bytes.NewBuffer(jsonData))
		suite.Require().NoError(err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := client.Do(req)
		suite.Require().NoError(err)
		defer resp.Body.Close()

		suite.Assert().Equal(http.StatusCreated, resp.StatusCode)
	}

	// Both users create orders
	var orderIDs []string
	for _, token := range userTokens {
		orderData := map[string]interface{}{
			"shipping_address": "Different Address for Each User",
		}

		jsonData, err := json.Marshal(orderData)
		suite.Require().NoError(err)

		req, err := http.NewRequest("POST", suite.GetServerURL()+"/api/v1/orders", bytes.NewBuffer(jsonData))
		suite.Require().NoError(err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := client.Do(req)
		suite.Require().NoError(err)
		defer resp.Body.Close()

		suite.Assert().Equal(http.StatusCreated, resp.StatusCode)

		var orderResp map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&orderResp)
		suite.Require().NoError(err)

		orderIDs = append(orderIDs, orderResp["id"].(string))
	}

	// Verify each user can only see their own orders
	for i, token := range userTokens {
		req, err := http.NewRequest("GET", suite.GetServerURL()+"/api/v1/orders", nil)
		suite.Require().NoError(err)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := client.Do(req)
		suite.Require().NoError(err)
		defer resp.Body.Close()

		suite.Assert().Equal(http.StatusOK, resp.StatusCode)

		var ordersResp map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&ordersResp)
		suite.Require().NoError(err)

		orders := ordersResp["orders"].([]interface{})
		suite.Assert().Equal(1, len(orders))

		order := orders[0].(map[string]interface{})
		suite.Assert().Equal(orderIDs[i], order["id"])
	}
}