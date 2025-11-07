package reports

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"time"

	"go-csr-platform/internal/domain/models"
)

// PDFService handles PDF generation for reports and receipts
type PDFService struct {
	templatesDir string
	outputDir    string
	templates    map[string]*template.Template
}

// ReportData represents data for generating reports
type ReportData struct {
	Title       string
	Period      string
	GeneratedAt time.Time
	Data        map[string]interface{}
}

// ReceiptData represents data for donation receipts
type ReceiptData struct {
	DonationID    string
	DonorName     string
	DonorEmail    string
	CampaignTitle string
	Amount        float64
	Currency      string
	DonationDate  time.Time
	TransactionID string
	ReceiptNumber string
	TaxDeductible bool
}

// NewPDFService creates a new PDF service
func NewPDFService() *PDFService {
	templatesDir := getEnv("PDF_TEMPLATES_DIR", "./templates/pdf")
	outputDir := getEnv("PDF_OUTPUT_DIR", "./output/pdf")

	// Create directories if they don't exist
	os.MkdirAll(templatesDir, 0755)
	os.MkdirAll(outputDir, 0755)

	return &PDFService{
		templatesDir: templatesDir,
		outputDir:    outputDir,
		templates:    make(map[string]*template.Template),
	}
}

// LoadTemplates loads PDF templates
func (ps *PDFService) LoadTemplates() error {
	templateFiles := map[string]string{
		"donation_receipt": "donation_receipt.html",
		"campaign_report":  "campaign_report.html",
		"user_report":      "user_report.html",
		"financial_report": "financial_report.html",
		"weekly_summary":   "weekly_summary.html",
		"monthly_summary":  "monthly_summary.html",
		"annual_report":    "annual_report.html",
	}

	for name, filename := range templateFiles {
		templatePath := filepath.Join(ps.templatesDir, filename)

		// Create template if file doesn't exist
		if _, err := os.Stat(templatePath); os.IsNotExist(err) {
			if err := ps.createDefaultTemplate(templatePath, name); err != nil {
				return fmt.Errorf("failed to create template %s: %w", name, err)
			}
		}

		tmpl, err := template.New(filename).Funcs(ps.getTemplateFunctions()).ParseFiles(templatePath)
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", name, err)
		}

		ps.templates[name] = tmpl
	}

	return nil
}

// GenerateDonationReceipt generates a PDF receipt for a donation
func (ps *PDFService) GenerateDonationReceipt(ctx context.Context, receiptData ReceiptData) ([]byte, error) {
	tmpl, exists := ps.templates["donation_receipt"]
	if !exists {
		return nil, fmt.Errorf("donation receipt template not found")
	}

	// Render HTML
	var htmlBuffer bytes.Buffer
	if err := tmpl.Execute(&htmlBuffer, receiptData); err != nil {
		return nil, fmt.Errorf("failed to render receipt template: %w", err)
	}

	// Convert HTML to PDF (mock implementation)
	// In a real implementation, you would use a library like:
	// - github.com/jung-kurt/gofpdf
	// - github.com/SebastiaanKlippert/go-wkhtmltopdf
	// - github.com/chromedp/chromedp for headless Chrome

	return ps.mockHTMLToPDF(htmlBuffer.Bytes())
}

// GenerateCampaignReport generates a comprehensive campaign report
func (ps *PDFService) GenerateCampaignReport(ctx context.Context, campaignID string, campaigns []models.Campaign, donations []models.Donation) ([]byte, error) {
	tmpl, exists := ps.templates["campaign_report"]
	if !exists {
		return nil, fmt.Errorf("campaign report template not found")
	}

	// Prepare report data
	reportData := ReportData{
		Title:       "Campaign Performance Report",
		Period:      fmt.Sprintf("%s to %s", time.Now().AddDate(0, -1, 0).Format("Jan 2, 2006"), time.Now().Format("Jan 2, 2006")),
		GeneratedAt: time.Now(),
		Data: map[string]interface{}{
			"campaigns": campaigns,
			"donations": donations,
			"summary":   ps.calculateCampaignSummary(campaigns, donations),
		},
	}

	// Render HTML
	var htmlBuffer bytes.Buffer
	if err := tmpl.Execute(&htmlBuffer, reportData); err != nil {
		return nil, fmt.Errorf("failed to render campaign report template: %w", err)
	}

	return ps.mockHTMLToPDF(htmlBuffer.Bytes())
}

// GenerateFinancialReport generates a financial summary report
func (ps *PDFService) GenerateFinancialReport(ctx context.Context, startDate, endDate time.Time, data map[string]interface{}) ([]byte, error) {
	tmpl, exists := ps.templates["financial_report"]
	if !exists {
		return nil, fmt.Errorf("financial report template not found")
	}

	reportData := ReportData{
		Title:       "Financial Summary Report",
		Period:      fmt.Sprintf("%s to %s", startDate.Format("Jan 2, 2006"), endDate.Format("Jan 2, 2006")),
		GeneratedAt: time.Now(),
		Data:        data,
	}

	var htmlBuffer bytes.Buffer
	if err := tmpl.Execute(&htmlBuffer, reportData); err != nil {
		return nil, fmt.Errorf("failed to render financial report template: %w", err)
	}

	return ps.mockHTMLToPDF(htmlBuffer.Bytes())
}

// GenerateUserReport generates a user activity report
func (ps *PDFService) GenerateUserReport(ctx context.Context, users []models.User, period string) ([]byte, error) {
	tmpl, exists := ps.templates["user_report"]
	if !exists {
		return nil, fmt.Errorf("user report template not found")
	}

	reportData := ReportData{
		Title:       "User Activity Report",
		Period:      period,
		GeneratedAt: time.Now(),
		Data: map[string]interface{}{
			"users":   users,
			"summary": ps.calculateUserSummary(users),
		},
	}

	var htmlBuffer bytes.Buffer
	if err := tmpl.Execute(&htmlBuffer, reportData); err != nil {
		return nil, fmt.Errorf("failed to render user report template: %w", err)
	}

	return ps.mockHTMLToPDF(htmlBuffer.Bytes())
}

// SavePDFToFile saves PDF content to a file
func (ps *PDFService) SavePDFToFile(ctx context.Context, content []byte, filename string) (string, error) {
	filePath := filepath.Join(ps.outputDir, filename)

	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to save PDF file: %w", err)
	}

	return filePath, nil
}

// getTemplateFunctions returns template helper functions
func (ps *PDFService) getTemplateFunctions() template.FuncMap {
	return template.FuncMap{
		"formatCurrency": func(amount float64) string {
			return fmt.Sprintf("$%.2f", amount)
		},
		"formatDate": func(date time.Time) string {
			return date.Format("January 2, 2006")
		},
		"formatDateTime": func(date time.Time) string {
			return date.Format("January 2, 2006 at 3:04 PM")
		},
		"add": func(a, b int) int {
			return a + b
		},
		"percentage": func(part, total float64) float64 {
			if total == 0 {
				return 0
			}
			return (part / total) * 100
		},
	}
}

// mockHTMLToPDF simulates HTML to PDF conversion
// In a real implementation, this would use a proper PDF generation library
func (ps *PDFService) mockHTMLToPDF(htmlContent []byte) ([]byte, error) {
	// This is a mock implementation
	// In production, you would use a real PDF generation library

	pdfHeader := []byte("%PDF-1.4\n")
	pdfContent := append(pdfHeader, []byte("Mock PDF content generated from HTML\n")...)
	pdfContent = append(pdfContent, []byte(fmt.Sprintf("Original HTML length: %d bytes\n", len(htmlContent)))...)
	pdfContent = append(pdfContent, []byte("Generated at: "+time.Now().Format(time.RFC3339)+"\n")...)

	return pdfContent, nil
}

// calculateCampaignSummary calculates summary statistics for campaigns
func (ps *PDFService) calculateCampaignSummary(campaigns []models.Campaign, donations []models.Donation) map[string]interface{} {
	summary := make(map[string]interface{})

	totalCampaigns := len(campaigns)
	totalGoal := 0.0
	totalRaised := 0.0
	activeCampaigns := 0

	for _, campaign := range campaigns {
		totalGoal += campaign.GoalAmount
		totalRaised += campaign.CurrentAmount
		if campaign.Status == models.StatusActive {
			activeCampaigns++
		}
	}

	totalDonations := len(donations)
	averageDonation := 0.0
	if totalDonations > 0 {
		donationSum := 0.0
		for _, donation := range donations {
			if donation.Status == models.DonationStatusCompleted {
				donationSum += donation.Amount
			}
		}
		averageDonation = donationSum / float64(totalDonations)
	}

	summary["total_campaigns"] = totalCampaigns
	summary["active_campaigns"] = activeCampaigns
	summary["total_goal"] = totalGoal
	summary["total_raised"] = totalRaised
	summary["total_donations"] = totalDonations
	summary["average_donation"] = averageDonation
	summary["completion_rate"] = (totalRaised / totalGoal) * 100

	return summary
}

// calculateUserSummary calculates summary statistics for users
func (ps *PDFService) calculateUserSummary(users []models.User) map[string]interface{} {
	summary := make(map[string]interface{})

	totalUsers := len(users)
	activeUsers := 0
	totalDonated := 0.0

	departmentCounts := make(map[string]int)
	roleCounts := make(map[string]int)

	for _, user := range users {
		if user.IsActive {
			activeUsers++
		}
		totalDonated += user.TotalDonated

		if user.Department != nil {
			departmentCounts[*user.Department]++
		}
		roleCounts[string(user.Role)]++
	}

	averageDonation := 0.0
	if totalUsers > 0 {
		averageDonation = totalDonated / float64(totalUsers)
	}

	summary["total_users"] = totalUsers
	summary["active_users"] = activeUsers
	summary["total_donated"] = totalDonated
	summary["average_donation"] = averageDonation
	summary["department_breakdown"] = departmentCounts
	summary["role_breakdown"] = roleCounts

	return summary
}

// createDefaultTemplate creates default PDF templates
func (ps *PDFService) createDefaultTemplate(templatePath, templateName string) error {
	dir := filepath.Dir(templatePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	var defaultContent string

	switch templateName {
	case "donation_receipt":
		defaultContent = `
<!DOCTYPE html>
<html>
<head>
    <title>Donation Receipt</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .header { text-align: center; margin-bottom: 30px; }
        .receipt-info { margin: 20px 0; }
        .amount { font-size: 24px; font-weight: bold; color: #2563eb; }
        .footer { margin-top: 40px; font-size: 12px; color: #666; }
    </style>
</head>
<body>
    <div class="header">
        <h1>ACME CSR Platform</h1>
        <h2>Donation Receipt</h2>
    </div>
    
    <div class="receipt-info">
        <p><strong>Receipt Number:</strong> {{.ReceiptNumber}}</p>
        <p><strong>Date:</strong> {{formatDate .DonationDate}}</p>
        <p><strong>Donor:</strong> {{.DonorName}}</p>
        <p><strong>Campaign:</strong> {{.CampaignTitle}}</p>
        <p><strong>Amount:</strong> <span class="amount">{{formatCurrency .Amount}}</span></p>
        <p><strong>Transaction ID:</strong> {{.TransactionID}}</p>
    </div>
    
    <div class="footer">
        <p>Thank you for your generous donation!</p>
        <p>Generated on {{formatDateTime .DonationDate}}</p>
    </div>
</body>
</html>`
	default:
		defaultContent = `
<!DOCTYPE html>
<html>
<head>
    <title>{{.Title}}</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .header { text-align: center; margin-bottom: 30px; }
    </style>
</head>
<body>
    <div class="header">
        <h1>ACME CSR Platform</h1>
        <h2>{{.Title}}</h2>
        <p>Period: {{.Period}}</p>
        <p>Generated: {{formatDateTime .GeneratedAt}}</p>
    </div>
</body>
</html>`
	}

	return os.WriteFile(templatePath, []byte(defaultContent), 0644)
}

// Helper function
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
