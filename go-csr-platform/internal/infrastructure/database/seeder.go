package database

import (
	"log"
	"time"

	"go-csr-platform/internal/domain/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedDatabase seeds the database with initial data
func SeedDatabase(db *gorm.DB) error {
	log.Println("Starting database seeding...")

	// Check if users already exist
	var userCount int64
	if err := db.Model(&models.User{}).Count(&userCount).Error; err != nil {
		return err
	}

	if userCount > 0 {
		log.Println("Database already seeded, skipping...")
		return nil
	}

	// Create admin users
	if err := createUsers(db); err != nil {
		return err
	}

	// Create sample campaigns
	if err := createCampaigns(db); err != nil {
		return err
	}

	// Create sample donations
	if err := createDonations(db); err != nil {
		return err
	}

	log.Println("Database seeding completed successfully!")
	return nil
}

func createUsers(db *gorm.DB) error {
	log.Println("Creating sample users...")

	// Hash password for all users (password: "password")
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	users := []models.User{
		{
			Name:           "Super Admin",
			Email:          "admin@acme.com",
			Password:       string(hashedPassword),
			EmployeeID:     stringPtr("EMP001"),
			Department:     stringPtr("IT"),
			Position:       stringPtr("System Administrator"),
			Role:           models.RoleSuperAdmin,
			IsActive:       true,
			TotalDonated:   5000.00,
			CampaignsCount: 2,
		},
		{
			Name:           "John Doe",
			Email:          "john.doe@acme.com",
			Password:       string(hashedPassword),
			EmployeeID:     stringPtr("EMP002"),
			Department:     stringPtr("Marketing"),
			Position:       stringPtr("Marketing Manager"),
			Role:           models.RoleUser,
			IsActive:       true,
			TotalDonated:   1500.00,
			CampaignsCount: 1,
		},
		{
			Name:           "Jane Smith",
			Email:          "jane.smith@acme.com",
			Password:       string(hashedPassword),
			EmployeeID:     stringPtr("EMP003"),
			Department:     stringPtr("HR"),
			Position:       stringPtr("HR Director"),
			Role:           models.RoleAdmin,
			IsActive:       true,
			TotalDonated:   2500.00,
			CampaignsCount: 1,
		},
		{
			Name:           "Bob Wilson",
			Email:          "bob.wilson@acme.com",
			Password:       string(hashedPassword),
			EmployeeID:     stringPtr("EMP004"),
			Department:     stringPtr("Engineering"),
			Position:       stringPtr("Senior Developer"),
			Role:           models.RoleUser,
			IsActive:       true,
			TotalDonated:   800.00,
			CampaignsCount: 0,
		},
	}

	for _, user := range users {
		if err := db.Create(&user).Error; err != nil {
			return err
		}
	}

	log.Printf("Created %d sample users", len(users))
	return nil
}

func createCampaigns(db *gorm.DB) error {
	log.Println("Creating sample campaigns...")

	// Get users for campaign creation
	var users []models.User
	if err := db.Find(&users).Error; err != nil {
		return err
	}

	if len(users) < 3 {
		return nil // Not enough users
	}

	campaigns := []models.Campaign{
		{
			Title:             "Clean Water Initiative",
			Slug:              "clean-water-initiative",
			Description:       "Providing clean water access to rural communities in developing regions. This initiative will build wells and water filtration systems.",
			ShortDescription:  stringPtr("Bringing clean water to communities in need"),
			UserID:            users[1].ID, // John Doe
			Category:          models.CategoryEnvironment,
			GoalAmount:        50000.00,
			CurrentAmount:     32000.00,
			DonorsCount:       156,
			StartDate:         time.Now().AddDate(0, -1, 0),
			EndDate:           time.Now().AddDate(0, 2, 0),
			Status:            models.StatusActive,
			IsFeatured:        true,
			ViewsCount:        1250,
			ImpactDescription: stringPtr("Expected to serve 500+ families with clean water access"),
			ApprovedAt:        timePtr(time.Now().AddDate(0, -1, 5)),
			ApprovedBy:        &users[2].ID, // Jane Smith (Admin)
		},
		{
			Title:             "Educational Scholarships Program",
			Slug:              "educational-scholarships-program",
			Description:       "Supporting underprivileged students with educational opportunities through scholarships and mentoring programs.",
			ShortDescription:  stringPtr("Empowering students through education"),
			UserID:            users[2].ID, // Jane Smith
			Category:          models.CategoryEducation,
			GoalAmount:        25000.00,
			CurrentAmount:     18500.00,
			DonorsCount:       89,
			StartDate:         time.Now().AddDate(0, -2, 0),
			EndDate:           time.Now().AddDate(0, 1, 0),
			Status:            models.StatusActive,
			IsFeatured:        false,
			ViewsCount:        890,
			ImpactDescription: stringPtr("Will provide scholarships for 25 students"),
			ApprovedAt:        timePtr(time.Now().AddDate(0, -2, 3)),
			ApprovedBy:        &users[0].ID, // Super Admin
		},
		{
			Title:             "Community Health Center",
			Slug:              "community-health-center",
			Description:       "Building a health center to serve local community members with basic healthcare services and preventive care.",
			ShortDescription:  stringPtr("Healthcare access for our community"),
			UserID:            users[0].ID, // Super Admin
			Category:          models.CategoryHealth,
			GoalAmount:        75000.00,
			CurrentAmount:     41000.00,
			DonorsCount:       203,
			StartDate:         time.Now().AddDate(0, -3, 0),
			EndDate:           time.Now().AddDate(0, 3, 0),
			Status:            models.StatusActive,
			IsFeatured:        true,
			ViewsCount:        2100,
			ImpactDescription: stringPtr("Will serve 1000+ community members annually"),
			ApprovedAt:        timePtr(time.Now().AddDate(0, -3, 2)),
			ApprovedBy:        &users[2].ID, // Jane Smith (Admin)
		},
		{
			Title:         "Youth Development Program",
			Slug:          "youth-development-program",
			Description:   "A comprehensive program focusing on youth development through sports, arts, and educational activities.",
			UserID:        users[1].ID, // John Doe
			Category:      models.CategoryCommunity,
			GoalAmount:    15000.00,
			CurrentAmount: 8500.00,
			DonorsCount:   45,
			StartDate:     time.Now().AddDate(0, 0, -15),
			EndDate:       time.Now().AddDate(0, 4, 0),
			Status:        models.StatusActive,
			IsFeatured:    false,
			ViewsCount:    650,
			ApprovedAt:    timePtr(time.Now().AddDate(0, 0, -10)),
			ApprovedBy:    &users[2].ID, // Jane Smith (Admin)
		},
	}

	for _, campaign := range campaigns {
		if err := db.Create(&campaign).Error; err != nil {
			return err
		}
	}

	log.Printf("Created %d sample campaigns", len(campaigns))
	return nil
}

func createDonations(db *gorm.DB) error {
	log.Println("Creating sample donations...")

	// Get users and campaigns
	var users []models.User
	var campaigns []models.Campaign

	if err := db.Find(&users).Error; err != nil {
		return err
	}
	if err := db.Find(&campaigns).Error; err != nil {
		return err
	}

	if len(users) < 3 || len(campaigns) < 3 {
		return nil // Not enough data
	}

	donations := []models.Donation{
		{
			UserID:        users[1].ID,     // John Doe
			CampaignID:    campaigns[0].ID, // Clean Water
			Amount:        500.00,
			Currency:      "USD",
			Status:        models.DonationStatusCompleted,
			PaymentMethod: paymentMethodPtr(models.PaymentMethodMock),
			TransactionID: stringPtr("TXN001"),
			IsAnonymous:   false,
			Message:       stringPtr("Great cause! Happy to contribute."),
			PaidAt:        timePtr(time.Now().AddDate(0, 0, -5)),
		},
		{
			UserID:        users[2].ID,     // Jane Smith
			CampaignID:    campaigns[1].ID, // Education
			Amount:        1000.00,
			Currency:      "USD",
			Status:        models.DonationStatusCompleted,
			PaymentMethod: paymentMethodPtr(models.PaymentMethodMock),
			TransactionID: stringPtr("TXN002"),
			IsAnonymous:   false,
			Message:       stringPtr("Education is the key to progress."),
			PaidAt:        timePtr(time.Now().AddDate(0, 0, -3)),
		},
		{
			UserID:        users[3].ID,     // Bob Wilson
			CampaignID:    campaigns[0].ID, // Clean Water
			Amount:        250.00,
			Currency:      "USD",
			Status:        models.DonationStatusCompleted,
			PaymentMethod: paymentMethodPtr(models.PaymentMethodMock),
			TransactionID: stringPtr("TXN003"),
			IsAnonymous:   true,
			PaidAt:        timePtr(time.Now().AddDate(0, 0, -1)),
		},
		{
			UserID:        users[0].ID,     // Super Admin
			CampaignID:    campaigns[2].ID, // Health Center
			Amount:        2000.00,
			Currency:      "USD",
			Status:        models.DonationStatusCompleted,
			PaymentMethod: paymentMethodPtr(models.PaymentMethodMock),
			TransactionID: stringPtr("TXN004"),
			IsAnonymous:   false,
			Message:       stringPtr("Healthcare is a fundamental right."),
			PaidAt:        timePtr(time.Now().AddDate(0, 0, -7)),
		},
	}

	for _, donation := range donations {
		if err := db.Create(&donation).Error; err != nil {
			return err
		}
	}

	log.Printf("Created %d sample donations", len(donations))
	return nil
}

// Helper functions
func stringPtr(s string) *string {
	return &s
}

func timePtr(t time.Time) *time.Time {
	return &t
}

func paymentMethodPtr(pm models.PaymentMethod) *models.PaymentMethod {
	return &pm
}
