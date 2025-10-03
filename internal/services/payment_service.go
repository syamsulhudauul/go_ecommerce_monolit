package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/models"
	"github.com/syamsulhudauul/ecommerce_monolit/internal/repositories"
	"gorm.io/gorm"
)

var (
	ErrPaymentNotFound    = errors.New("payment not found")
	ErrPaymentAlreadyPaid = errors.New("payment already completed")
	ErrInvalidAmount      = errors.New("invalid payment amount")
)

type PaymentService interface {
	CreatePayment(orderID uuid.UUID, paymentMethod models.PaymentMethod, amount float64) (*models.Payment, error)
	ProcessPayment(paymentID uuid.UUID, transactionID string, paymentDetails map[string]interface{}) error
	GetPayment(id uuid.UUID) (*models.Payment, error)
	GetPaymentByOrder(orderID uuid.UUID) (*models.Payment, error)
	RefundPayment(paymentID uuid.UUID) error
}

type paymentService struct {
	paymentRepo repositories.PaymentRepository
	orderRepo   repositories.OrderRepository
}

func NewPaymentService(paymentRepo repositories.PaymentRepository, orderRepo repositories.OrderRepository) PaymentService {
	return &paymentService{
		paymentRepo: paymentRepo,
		orderRepo:   orderRepo,
	}
}

func (s *paymentService) CreatePayment(orderID uuid.UUID, paymentMethod models.PaymentMethod, amount float64) (*models.Payment, error) {
	// Verify order exists
	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}

	// Validate amount matches order total
	if amount != order.Total {
		return nil, ErrInvalidAmount
	}

	// Check if payment already exists for this order
	existingPayment, err := s.paymentRepo.GetByOrderID(orderID)
	if err == nil && existingPayment.Status == models.PaymentStatusCompleted {
		return nil, ErrPaymentAlreadyPaid
	}

	// Create payment
	payment := &models.Payment{
		OrderID:       orderID,
		PaymentMethod: paymentMethod,
		Status:        models.PaymentStatusPending,
		Amount:        amount,
	}

	err = s.paymentRepo.Create(payment)
	if err != nil {
		return nil, err
	}

	return payment, nil
}

func (s *paymentService) ProcessPayment(paymentID uuid.UUID, transactionID string, paymentDetails map[string]interface{}) error {
	// Get payment
	payment, err := s.paymentRepo.GetByID(paymentID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrPaymentNotFound
		}
		return err
	}

	// Check if already processed
	if payment.Status == models.PaymentStatusCompleted {
		return ErrPaymentAlreadyPaid
	}

	// Simulate payment processing (in real app, this would integrate with payment gateway)
	success := s.simulatePaymentProcessing(payment.PaymentMethod, payment.Amount)

	if success {
		// Update payment status
		now := time.Now()
		payment.Status = models.PaymentStatusCompleted
		payment.TransactionID = &transactionID
		payment.PaymentDetails = paymentDetails
		payment.PaidAt = &now

		err = s.paymentRepo.Update(payment)
		if err != nil {
			return err
		}

		// Update order status
		err = s.orderRepo.UpdateStatus(payment.OrderID, models.OrderStatusProcessing)
		if err != nil {
			return err
		}
	} else {
		// Payment failed
		payment.Status = models.PaymentStatusFailed
		err = s.paymentRepo.Update(payment)
		if err != nil {
			return err
		}
		return errors.New("payment processing failed")
	}

	return nil
}

func (s *paymentService) GetPayment(id uuid.UUID) (*models.Payment, error) {
	payment, err := s.paymentRepo.GetByID(id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	return payment, nil
}

func (s *paymentService) GetPaymentByOrder(orderID uuid.UUID) (*models.Payment, error) {
	payment, err := s.paymentRepo.GetByOrderID(orderID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}
	return payment, nil
}

func (s *paymentService) RefundPayment(paymentID uuid.UUID) error {
	// Get payment
	payment, err := s.paymentRepo.GetByID(paymentID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrPaymentNotFound
		}
		return err
	}

	// Check if payment can be refunded
	if payment.Status != models.PaymentStatusCompleted {
		return errors.New("only completed payments can be refunded")
	}

	// Simulate refund processing
	success := s.simulateRefundProcessing(payment)

	if success {
		payment.Status = models.PaymentStatusRefunded
		err = s.paymentRepo.Update(payment)
		if err != nil {
			return err
		}

		// Update order status
		err = s.orderRepo.UpdateStatus(payment.OrderID, models.OrderStatusCancelled)
		if err != nil {
			return err
		}
	} else {
		return errors.New("refund processing failed")
	}

	return nil
}

// simulatePaymentProcessing simulates payment gateway processing
func (s *paymentService) simulatePaymentProcessing(method models.PaymentMethod, amount float64) bool {
	// Simulate different success rates for different payment methods
	switch method {
	case models.PaymentMethodCreditCard:
		return amount < 10000 // Fail for amounts over $100
	case models.PaymentMethodBankTransfer:
		return amount < 50000 // Fail for amounts over $500
	case models.PaymentMethodEWallet:
		return true // Always succeed for E-Wallet
	default:
		return false
	}
}

// simulateRefundProcessing simulates refund processing
func (s *paymentService) simulateRefundProcessing(payment *models.Payment) bool {
	// Simulate refund processing (in real app, this would integrate with payment gateway)
	fmt.Printf("Processing refund for payment %s, amount: %.2f\n", payment.ID, payment.Amount)
	return true // Always succeed for simulation
}