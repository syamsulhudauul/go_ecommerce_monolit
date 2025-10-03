package integration

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
)

func (suite *IntegrationTestSuite) TestGetProducts() {
	suite.SetupBasicTestData()

	// Test getting all products
	resp, err := http.Get(suite.GetServerURL() + "/api/v1/products")
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var productsResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&productsResp)
	suite.Require().NoError(err)

	suite.Assert().Contains(productsResp, "products")
	products := productsResp["products"].([]interface{})
	suite.Assert().GreaterOrEqual(len(products), 1)

	// Verify product structure
	product := products[0].(map[string]interface{})
	suite.Assert().Contains(product, "id")
	suite.Assert().Contains(product, "name")
	suite.Assert().Contains(product, "price")
	suite.Assert().Contains(product, "stock")
}

func (suite *IntegrationTestSuite) TestGetSingleProduct() {
	suite.SetupBasicTestData()

	// Test getting a specific product
	resp, err := http.Get(suite.GetServerURL() + "/api/v1/products/" + suite.testProduct.ID.String())
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var productResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&productResp)
	suite.Require().NoError(err)

	suite.Assert().Equal(suite.testProduct.Name, productResp["name"])
	suite.Assert().Equal(suite.testProduct.Price, productResp["price"])
	suite.Assert().Equal(float64(suite.testProduct.Stock), productResp["stock"])
}

func (suite *IntegrationTestSuite) TestGetNonExistentProduct() {
	// Test getting a non-existent product
	nonExistentID := uuid.New()
	resp, err := http.Get(suite.GetServerURL() + "/api/v1/products/" + nonExistentID.String())
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusNotFound, resp.StatusCode)
}

func (suite *IntegrationTestSuite) TestCheckProductStock() {
	suite.SetupBasicTestData()

	// Test checking product stock
	resp, err := http.Get(suite.GetServerURL() + "/api/v1/products/" + suite.testProduct.ID.String() + "/stock")
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	var stockResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&stockResp)
	suite.Require().NoError(err)

	suite.Assert().Contains(stockResp, "stock")
	suite.Assert().Equal(float64(suite.testProduct.Stock), stockResp["stock"])
}

func (suite *IntegrationTestSuite) TestAdminProductOperations() {
	suite.SetupBasicTestData()

	// Login as admin
	loginData := map[string]string{
		"email":    "admin@test.com",
		"password": "admin123",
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

	// Test creating a new product
	newProductData := map[string]interface{}{
		"category_id": suite.testCategory.ID.String(),
		"sku":         "TEST-SKU-001",
		"name":        "New Test Product",
		"description": "A new test product",
		"price":       199.99,
		"stock":       20,
		"is_active":   true,
	}

	jsonData, err = json.Marshal(newProductData)
	suite.Require().NoError(err)

	req, err := http.NewRequest("POST", suite.GetServerURL()+"/api/v1/products", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	client := &http.Client{}
	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusCreated, resp.StatusCode)

	var createResp map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&createResp)
	suite.Require().NoError(err)

	createdProductID := createResp["id"].(string)
	suite.Assert().NotEmpty(createdProductID)

	// Verify product was created in database
	var createdProduct models.Product
	err = suite.db.Where("id = ?", createdProductID).First(&createdProduct).Error
	suite.Require().NoError(err)
	suite.Assert().Equal("New Test Product", createdProduct.Name)
	suite.Assert().Equal(199.99, createdProduct.Price)

	// Test updating the product
	updateData := map[string]interface{}{
		"name":  "Updated Test Product",
		"price": 249.99,
		"stock": 25,
	}

	jsonData, err = json.Marshal(updateData)
	suite.Require().NoError(err)

	req, err = http.NewRequest("PUT", suite.GetServerURL()+"/api/v1/products/"+createdProductID, bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	// Verify product was updated
	err = suite.db.Where("id = ?", createdProductID).First(&createdProduct).Error
	suite.Require().NoError(err)
	suite.Assert().Equal("Updated Test Product", createdProduct.Name)
	suite.Assert().Equal(249.99, createdProduct.Price)

	// Test updating stock
	stockUpdateData := map[string]interface{}{
		"stock": 30,
	}

	jsonData, err = json.Marshal(stockUpdateData)
	suite.Require().NoError(err)

	req, err = http.NewRequest("PUT", suite.GetServerURL()+"/api/v1/products/"+createdProductID+"/stock", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	// Verify stock was updated
	err = suite.db.Where("id = ?", createdProductID).First(&createdProduct).Error
	suite.Require().NoError(err)
	suite.Assert().Equal(30, createdProduct.Stock)

	// Test deleting the product
	req, err = http.NewRequest("DELETE", suite.GetServerURL()+"/api/v1/products/"+createdProductID, nil)
	suite.Require().NoError(err)
	req.Header.Set("Authorization", "Bearer "+adminToken)

	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusOK, resp.StatusCode)

	// Verify product was deleted
	err = suite.db.Where("id = ?", createdProductID).First(&createdProduct).Error
	suite.Assert().Error(err) // Should return error because product doesn't exist
}

func (suite *IntegrationTestSuite) TestNonAdminCannotManageProducts() {
	suite.SetupBasicTestData()

	// Login as regular user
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

	// Try to create a product as regular user
	newProductData := map[string]interface{}{
		"category_id": suite.testCategory.ID.String(),
		"sku":         "TEST-SKU-002",
		"name":        "Unauthorized Product",
		"price":       99.99,
		"stock":       10,
	}

	jsonData, err = json.Marshal(newProductData)
	suite.Require().NoError(err)

	req, err := http.NewRequest("POST", suite.GetServerURL()+"/api/v1/products", bytes.NewBuffer(jsonData))
	suite.Require().NoError(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)

	client := &http.Client{}
	resp, err = client.Do(req)
	suite.Require().NoError(err)
	defer resp.Body.Close()

	suite.Assert().Equal(http.StatusForbidden, resp.StatusCode)
}