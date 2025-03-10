package customerAuth

type CustomerForgotPasswordReqDto struct {
	Email string `json:"email" bson:"email"`
}

type CustomerResponseDto struct {
	Status        bool   `json:"status"`
	Message       string `json:"message"`
	IsNewCustomer bool   `json:"isNewCustomer"`
}

type ResetPasswordAfterOtpReqDto struct {
	Email           string `json:"email" bson:"email"`
	NewPassword     string `json:"newPassword" bson:"newPassword"`
	ConfirmPassword string `json:"confirmPassword" bson:"confirmPassword"`
}

type VerifyOtpReqDto struct {
	Email      string `json:"email" bson:"email"`
	EnteredOTP string `json:"otp" bson:"otp"`
}

type UserPasswordResDto struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Url     string `json:"url"`
}

type ResendOtpReqDto struct {
	Email string `json:"email" bson:"email"`
}
