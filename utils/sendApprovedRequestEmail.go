package utils

import (
	"fmt"
	"os"
	"strings"
)

func SendApprovedRequestEmail(userEmail string, userName string, roleName string) error {
	emailBody := getApprovedRequestEmailData()
	emailBody = strings.ReplaceAll(emailBody, "[Insert Login URL]", os.Getenv("WEBSITE_URL"))
	emailBody = strings.ReplaceAll(emailBody, "[User's Name]", userName)
	emailBody = strings.ReplaceAll(emailBody, "[Role Name]", roleName)
	senderEmail := os.Getenv("SENDER_EMAIL")
	emailData := Email{
		From: EmailFrom{
			Address: senderEmail,
			Name:    "Total Wireless Tracker",
		},
		To: []EmailTo{{
			EmailAddress: EmailAddress{
				Address: userEmail,
			},
		}},
		Subject:  "New Otp",
		HTMLBody: emailBody,
	}

	err := SendTransactionalEmail(emailData)
	if err != nil {
		return fmt.Errorf("Failed to send email: %s", err)
	}

	return nil
}

func getApprovedRequestEmailData() string {
	return `<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title></title>
    <style>
      body {
        font-family: Arial, sans-serif;
        line-height: 1.6;
        margin: 0;
        padding: 0;
      }

      table {
        width: 100%;
        max-width: 600px;
        margin: 0 auto;
      }

      th,
      td {
        padding: 10px;
        text-align: left;
        border-bottom: 1px solid #ddd;
      }

      th {
        background-color: #4caf50;
        color: white;
      }
    </style>
  </head>

  <body>
    <table>
      <tr>
        <td style="border: none">
          <h2 style="margin-bottom: 0">
            Your Role Request Has Been Approved – Access Granted
          </h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p><b>Dear [User's Name],</b></p>
          <p>
            We are pleased to inform you that your request for the [Role Name]
            role has been approved. You can now log in and access the platform
            using your credentials.
          </p>
           <p><b>Login URL</b>:<a href="[Insert Login URL]">[Insert Login URL]</a></p>
		    <p>
            If you have any questions, feel free to reach out to our
            support team.
          </p>
          <p>We’re excited to have you on board!</p>
          <p>
            Best Regards
          </p>
        </td>
      </tr>
      <tr>
        <td
          colspan="2"
          style="text-align: center; padding: 15px; background-color: #f4f4f4"
        >
          <p>
            This is a notification email from <b>The TBV Rep Assist Team</b>.
            Please do not reply to this email.
          </p>
        </td>
      </tr>
    </table>
  </body>
</html>

`
}
