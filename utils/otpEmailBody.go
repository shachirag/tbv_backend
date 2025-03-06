package utils

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func OtpEmailBodyText(otp string) *string {
	s := fmt.Sprintf(`## Link for Tbv Invitation

Please use the Tbv Invitation.

<strong style="font-size: 130%%">%v</strong>

If you didn’t request this, you can ignore this email.

Thanks,
***Meadows***`, otp)

	return aws.String(s)
}

func OtpEmailBodyHtml(userEmail string, invitationLink string) *string {
	s := `<!DOCTYPE html>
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
          <h2 style="margin-bottom: 0">Hi [Recipient Name],</h2>
        </td>
      </tr>
      <tr>
        <td colspan="2" style="padding: 10px">
          <p></p>
          <p>
            We received a request to reset the password for your Total Wireless Tracker
            account. To proceed, please use the following link:
          </p>
		   <p>
            Email: [Email]
          </p>
          
                  <p>Registration Link: <a href="" style="color:blue;"> [Invitation URL]</a></p>
          
          <p>
            This link is valid for 20 minutes and is required to verify
            your identity. After clicking the link, you will be prompted to
            create a new password.
          </p>
          <p>
            If you didn't request this, please ignore this email. The link will expire in 20 minutes.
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
            This is a notification email from <b>The Total Wireless Tracker Team</b>.<br />
            Please do not reply to this email.
          </p>
        </td>
      </tr>
    </table>
  </body>
</html>`
	s = strings.ReplaceAll(s, "[Email]", userEmail)
	s = strings.ReplaceAll(s, "[Recipient Name]", "User")
	s = strings.ReplaceAll(s, "[Invitation URL]", invitationLink)
	str := aws.String(s)
	return str
}
