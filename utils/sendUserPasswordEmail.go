package utils

import (
	"fmt"
	"os"
	"strings"
)

func SendUserPasswordEmail(userEmail string, userName string, password string) error {
	emailBody := getUserPasswordEmailData()
	emailBody = strings.ReplaceAll(emailBody, "[User Name]", userName)
	emailBody = strings.ReplaceAll(emailBody, "[Your Username]", userEmail)
	emailBody = strings.ReplaceAll(emailBody, "[Your Password]", password)
	emailBody = strings.ReplaceAll(emailBody, "[Website URL]", os.Getenv("WEBSITE_URL"))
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
		Subject:  "User Credentials",
		HTMLBody: emailBody,
	}

	err := SendTransactionalEmail(emailData)
	if err != nil {
		return fmt.Errorf("Failed to send email: %s", err)
	}

	return nil
}

func getUserPasswordEmailData() string {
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
          <h2 style="margin-bottom: 0">Welcome to Total Wireless Tracker!</h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p>Hi [User Name],</p>
          <p>
            An admin has created an account for you on Total Wireless Tracker. Here are
            your login details:
          </p>
          <p>
            Username: [Your Username]<br />
            Password: [Your Password]
          </p>
          <p>
            You can log in using the following URL: <a href="[Website URL]">[Website URL]</a>
          </p>
          <p>
            Please make sure to update your password after logging in for the
            first time. If you have any questions, feel free to reach out to our
            support team.
          </p>

          <p>
            Best Regards,<br />
            <b>The Total Wireless Tracker Team</b>
          </p>
        </td>
      </tr>
      <tr>
        <td
          colspan="2"
          style="text-align: center; padding: 15px; background-color: #f4f4f4"
        >
          <p>
            This is a notification email from <b>The Total Wireless Tracker Team</b>.
            Please do not reply to this email.
          </p>
        </td>
      </tr>
    </table>
  </body>
</html>
`
}
