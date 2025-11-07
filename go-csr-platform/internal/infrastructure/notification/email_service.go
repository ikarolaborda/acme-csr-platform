package notification

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"net/smtp"
	"os"
	"path/filepath"
)

// EmailService handles email notifications
type EmailService struct {
	smtpHost  string
	smtpPort  string
	username  string
	password  string
	fromEmail string
	fromName  string
	templates map[string]*template.Template
}

// EmailData represents data for email templates
type EmailData struct {
	Subject      string
	ToEmail      string
	ToName       string
	TemplateData map[string]interface{}
}

// NewEmailService creates a new email service
func NewEmailService() *EmailService {
	return &EmailService{
		smtpHost:  getEnv("SMTP_HOST", "localhost"),
		smtpPort:  getEnv("SMTP_PORT", "587"),
		username:  getEnv("SMTP_USERNAME", ""),
		password:  getEnv("SMTP_PASSWORD", ""),
		fromEmail: getEnv("FROM_EMAIL", "noreply@acme.com"),
		fromName:  getEnv("FROM_NAME", "ACME CSR Platform"),
		templates: make(map[string]*template.Template),
	}
}

// LoadTemplates loads email templates from the templates directory
func (es *EmailService) LoadTemplates(templatesDir string) error {
	templateFiles := map[string]string{
		"campaign_created":   "campaign_created.html",
		"campaign_approved":  "campaign_approved.html",
		"campaign_rejected":  "campaign_rejected.html",
		"donation_received":  "donation_received.html",
		"donation_receipt":   "donation_receipt.html",
		"user_welcome":       "user_welcome.html",
		"campaign_milestone": "campaign_milestone.html",
		"campaign_completed": "campaign_completed.html",
		"weekly_report":      "weekly_report.html",
	}

	for name, filename := range templateFiles {
		templatePath := filepath.Join(templatesDir, filename)

		// Create template if file doesn't exist
		if _, err := os.Stat(templatePath); os.IsNotExist(err) {
			if err := es.createDefaultTemplate(templatePath, name); err != nil {
				return fmt.Errorf("failed to create template %s: %w", name, err)
			}
		}

		tmpl, err := template.ParseFiles(templatePath)
		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", name, err)
		}

		es.templates[name] = tmpl
	}

	return nil
}

// SendEmail sends an email using the specified template
func (es *EmailService) SendEmail(ctx context.Context, templateName string, emailData EmailData) error {
	tmpl, exists := es.templates[templateName]
	if !exists {
		return fmt.Errorf("template %s not found", templateName)
	}

	// Render template
	var body bytes.Buffer
	if err := tmpl.Execute(&body, emailData.TemplateData); err != nil {
		return fmt.Errorf("failed to render template: %w", err)
	}

	// Prepare email
	mime := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	subject := fmt.Sprintf("Subject: %s\n", emailData.Subject)
	message := []byte(subject + mime + body.String())

	// Send email
	if es.username == "" || es.password == "" {
		// Mock mode for development
		fmt.Printf("📧 [MOCK EMAIL] To: %s, Subject: %s\n", emailData.ToEmail, emailData.Subject)
		fmt.Printf("Body: %s\n", body.String()[:100]+"...")
		return nil
	}

	auth := smtp.PlainAuth("", es.username, es.password, es.smtpHost)
	err := smtp.SendMail(
		es.smtpHost+":"+es.smtpPort,
		auth,
		es.fromEmail,
		[]string{emailData.ToEmail},
		message,
	)

	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// SendCampaignCreatedNotification sends notification when a campaign is created
func (es *EmailService) SendCampaignCreatedNotification(ctx context.Context, campaignTitle, userEmail, userName string) error {
	return es.SendEmail(ctx, "campaign_created", EmailData{
		Subject: fmt.Sprintf("Your campaign '%s' has been submitted for review", campaignTitle),
		ToEmail: userEmail,
		ToName:  userName,
		TemplateData: map[string]interface{}{
			"UserName":      userName,
			"CampaignTitle": campaignTitle,
			"ReviewMessage": "Your campaign has been submitted and is currently under review by our admin team.",
		},
	})
}

// SendCampaignApprovedNotification sends notification when a campaign is approved
func (es *EmailService) SendCampaignApprovedNotification(ctx context.Context, campaignTitle, userEmail, userName string) error {
	return es.SendEmail(ctx, "campaign_approved", EmailData{
		Subject: fmt.Sprintf("Great news! Your campaign '%s' has been approved", campaignTitle),
		ToEmail: userEmail,
		ToName:  userName,
		TemplateData: map[string]interface{}{
			"UserName":      userName,
			"CampaignTitle": campaignTitle,
			"Message":       "Congratulations! Your campaign has been approved and is now live.",
		},
	})
}

// SendCampaignRejectedNotification sends notification when a campaign is rejected
func (es *EmailService) SendCampaignRejectedNotification(ctx context.Context, campaignTitle, userEmail, userName, reason string) error {
	return es.SendEmail(ctx, "campaign_rejected", EmailData{
		Subject: fmt.Sprintf("Update needed for your campaign '%s'", campaignTitle),
		ToEmail: userEmail,
		ToName:  userName,
		TemplateData: map[string]interface{}{
			"UserName":      userName,
			"CampaignTitle": campaignTitle,
			"Reason":        reason,
			"Message":       "Your campaign needs some updates before it can be approved.",
		},
	})
}

// SendDonationReceivedNotification sends notification when a donation is received
func (es *EmailService) SendDonationReceivedNotification(ctx context.Context, campaignTitle, donorEmail, donorName string, amount float64) error {
	return es.SendEmail(ctx, "donation_received", EmailData{
		Subject: fmt.Sprintf("Thank you for your donation to '%s'", campaignTitle),
		ToEmail: donorEmail,
		ToName:  donorName,
		TemplateData: map[string]interface{}{
			"DonorName":     donorName,
			"CampaignTitle": campaignTitle,
			"Amount":        fmt.Sprintf("$%.2f", amount),
			"Message":       "Thank you for making a difference through your generous donation.",
		},
	})
}

// SendDonationReceiptNotification sends a donation receipt
func (es *EmailService) SendDonationReceiptNotification(ctx context.Context, receiptData map[string]interface{}) error {
	return es.SendEmail(ctx, "donation_receipt", EmailData{
		Subject:      "Your donation receipt",
		ToEmail:      receiptData["donor_email"].(string),
		ToName:       receiptData["donor_name"].(string),
		TemplateData: receiptData,
	})
}

// SendWeeklyReportNotification sends weekly reports to admins
func (es *EmailService) SendWeeklyReportNotification(ctx context.Context, adminEmail, adminName string, reportData map[string]interface{}) error {
	return es.SendEmail(ctx, "weekly_report", EmailData{
		Subject:      "Weekly CSR Platform Report",
		ToEmail:      adminEmail,
		ToName:       adminName,
		TemplateData: reportData,
	})
}

// createDefaultTemplate creates a default template if it doesn't exist
func (es *EmailService) createDefaultTemplate(templatePath, templateName string) error {
	// Ensure directory exists
	dir := filepath.Dir(templatePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	var defaultContent string
	switch templateName {
	case "campaign_created":
		defaultContent = `
<!DOCTYPE html>
<html>
<head>
    <title>Campaign Submitted</title>
</head>
<body>
    <h2>Hello {{.UserName}},</h2>
    <p>Your campaign "<strong>{{.CampaignTitle}}</strong>" has been submitted for review.</p>
    <p>{{.ReviewMessage}}</p>
    <p>You'll receive another email once the review is complete.</p>
    <br>
    <p>Best regards,<br>ACME CSR Platform Team</p>
</body>
</html>`
	case "campaign_approved":
		defaultContent = `
<!DOCTYPE html>
<html>
<head>
    <title>Campaign Approved</title>
</head>
<body>
    <h2>Congratulations {{.UserName}}!</h2>
    <p>Your campaign "<strong>{{.CampaignTitle}}</strong>" has been approved and is now live.</p>
    <p>{{.Message}}</p>
    <p>Your campaign is now accepting donations and will be visible to all employees.</p>
    <br>
    <p>Best regards,<br>ACME CSR Platform Team</p>
</body>
</html>`
	case "donation_received":
		defaultContent = `
<!DOCTYPE html>
<html>
<head>
    <title>Thank You for Your Donation</title>
</head>
<body>
    <h2>Thank you, {{.DonorName}}!</h2>
    <p>Your donation of <strong>{{.Amount}}</strong> to "{{.CampaignTitle}}" has been received.</p>
    <p>{{.Message}}</p>
    <p>Your generosity helps make our community a better place.</p>
    <br>
    <p>With gratitude,<br>ACME CSR Platform Team</p>
</body>
</html>`
	default:
		defaultContent = `
<!DOCTYPE html>
<html>
<head>
    <title>ACME CSR Platform</title>
</head>
<body>
    <h2>Hello!</h2>
    <p>This is a notification from the ACME CSR Platform.</p>
    <br>
    <p>Best regards,<br>ACME CSR Platform Team</p>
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
