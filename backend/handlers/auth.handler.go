package handlers

import (
	"crypto/rand"
	"encoding/base32"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-gerbang/config"
	"go-gerbang/database"
	"go-gerbang/models"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/utils/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

var TimeNow = time.Now()
var ExpiredReset = int64(24 * 60 * 60 * 1000)
var ExpiredTOTP = int64(2 * 60 * 1000)
var HttpClient = &http.Client{}

func GeneratePasswordHash(raw string) string {
	hash, err := bcrypt.GenerateFromPassword([]byte(raw), 10)
	if err != nil {
		panic(err)
	}
	return string(hash)
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func GenerateResetRandom(length int) string {
	createdTime := time.Now()
	expiryTime := createdTime.Add(24 * time.Hour)
	expiryUnixMilli := expiryTime.UnixMilli()
	expiryTimeStr := strconv.FormatInt(expiryUnixMilli, 10)

	resetRandom := utils.GenerateSecureToken(length) + "_" + expiryTimeStr
	return resetRandom
}

func IsPasswordResetTokenValid(token string) bool {
	chunks := strings.Split(token, "_")
	if len(chunks) < 2 {
		return false
	}

	intUnixMilli, err := strconv.ParseInt(chunks[1], 10, 64)
	if err != nil {
		log.Fatal(err)
	}

	intUnixSec := intUnixMilli / 1000

	nowSec := time.Now().Unix()

	return nowSec <= intUnixSec+ExpiredReset
}

func GenerateTOTPSecret() (string, error) {
	// Generate 20 bytes for TOTP secret (160 bits)
	secret := make([]byte, 20)
	_, err := rand.Read(secret)
	if err != nil {
		// return "", fmt.Errorf("failed to generate secret: %w", err)
		return "", err
	}

	// Encode to base32 for TOTP
	encodedSecret := base32.StdEncoding.EncodeToString(secret)
	return encodedSecret, nil
}

// Generate TOTP passcode
func GeneratePassCode(secret string) (string, error) {
	passcode, err := totp.GenerateCodeCustom(secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA512,
	})
	if err != nil {
		// return "", fmt.Errorf("failed to generate passcode: %w", err)
		return "", err
	}

	return passcode, nil
}

// Verify TOTP passcode
func VerifyPassCode(secret string, passcode string) (bool, error) {
	isValid, err := totp.ValidateCustom(passcode, secret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA512,
	})

	if err != nil {
		// return false, fmt.Errorf("failed to verify passcode: %w", err)
		return false, err
	}

	return isValid, nil
}

// Generate OTP with expiry (simplified version using TOTP)
func GenerateOTP(length int, randomType *string) (string, error) {
	createdTime := time.Now()
	expiryTime := createdTime.Add(10 * time.Minute)
	expiryUnixMilli := expiryTime.UnixMilli()
	expiryTimeStr := strconv.FormatInt(expiryUnixMilli, 10)

	// Use RandomString for OTP code
	otpCode, err := RandomString(length, randomType)
	if err != nil {
		return "", err
	}

	return otpCode + "_" + expiryTimeStr, nil
}

func IsOTPValid(otp string) bool {
	chunks := strings.Split(otp, "_")
	if len(chunks) < 2 {
		return false
	}

	intUnixMilli, err := strconv.ParseInt(chunks[1], 10, 64)
	if err != nil {
		log.Printf("Error parsing OTP timestamp: %v", err)
		return false
	}

	intUnixSec := intUnixMilli / 1000
	nowSec := time.Now().Unix()

	// Check if OTP expired (10 minutes validity)
	return nowSec <= intUnixSec
}

// Extract OTP code only (without expiry)
func GetOTPCode(otp string) string {
	chunks := strings.Split(otp, "_")
	if len(chunks) > 0 {
		return chunks[0]
	}
	return ""
}

func EnableTOTP(userId string) (string, string, error) {
	secret, err := GenerateTOTPSecret()
	if err != nil {
		return "", "", err
	}

	// Generate QR code URL for authenticator apps
	qrCodeURL := fmt.Sprintf("otpauth://totp/%s?secret=%s&issuer=YourApp", userId, secret)

	// Store secret in database
	if err := models.UpdateUserTOTPSecret(userId, secret).Error; err != nil {
		return "", "", err
	}

	return secret, qrCodeURL, nil
}

// GOOGLE VALIDATION SIGN IN
// func VerifyIdTokenGoogle(ctx context.Context, idToken string, audience string) (*idtoken.Payload, error) {
// 	payload, err := idtoken.Validate(ctx, idToken, audience)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return payload, nil
// }

// SUPPORT FUNCTION
func SendSafeUserData(user *models.User, randString string) models.UserData {
	return models.UserData{
		IdAccount:       user.IdAccount.String(),
		IdentityNumber:  user.IdentityNumber,
		Username:        user.Username,
		FullName:        user.FullName,
		Email:           user.Email,
		PhoneNumber:     user.PhoneNumber,
		AuthKey:         randString,
		StatusAccount:   user.StatusAccount,
		UsedPin:         user.UsedPin,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
		LoginIp:         user.LoginIp,
		LoginAttempts:   user.LoginAttempts,
		LoginTime:       user.LoginTime,
		UserAssignments: user.UserAssignments,
	}
}

func GenerateTokenJWT(user_data models.UserData, isRefresh bool) (string, error) {
	token := jwt.New(jwt.SigningMethodHS512)

	claims := token.Claims.(jwt.MapClaims)
	claims["id_account"] = user_data.IdAccount
	claims["username"] = user_data.Username
	claims["full_name"] = user_data.FullName
	claims["email"] = user_data.Email
	claims["status_account"] = user_data.StatusAccount
	claims["user_assignments"] = user_data.UserAssignments

	if isRefresh {
		claims["identity_number"] = user_data.IdentityNumber
		claims["username"] = user_data.Username
		claims["phone_number"] = user_data.PhoneNumber
		claims["date_of_birth"] = user_data.DateOfBirth
		claims["auth_key"] = user_data.AuthKey
		claims["used_pin"] = user_data.UsedPin
		claims["is_google_account"] = user_data.IsGoogleAccount
		claims["login_ip"] = user_data.LoginIp
		claims["login_attempts"] = user_data.LoginAttempts
		claims["login_time"] = user_data.LoginTime
		claims["created_at"] = user_data.CreatedAt
		claims["updated_at"] = user_data.UpdatedAt
	}

	if isRefresh {
		claims["exp"] = time.Now().Add(config.RefreshAuthTimeCache).Unix()
		claims["typ"] = "refresh"
		claims["jti"] = uuid.New().String()
	} else {
		claims["exp"] = time.Now().Add(config.AuthTimeCache).Unix()
		claims["typ"] = "access"
	}

	t, err := token.SignedString([]byte(config.SecretKey))
	if err != nil {
		return "", err
	}

	if isRefresh {
		err = database.RedisDb.Set(database.RedisCtx, "refresh:"+user_data.IdAccount, t, config.RefreshAuthTimeCache).Err()
		if err != nil {
			return "", err
		}
	}

	return t, nil
}

func ValidateUserLoginIp(user_data models.UserData, c fiber.Ctx) error {
	var count int64

	database.GDB.Table("user_log_ip").Where("user_id = ? AND ip_login = ?", user_data.IdAccount, user_data.LoginIp).Count(&count)

	if count == 0 && user_data.LoginIp != "127.0.0.1" {
		return errors.New("you're login in new IP, please identify yourself first")
	}

	return nil
}

// func GenerateRefreshToken(user_data models.UserData) (string, error) {
// 	token := jwt.New(jwt.SigningMethodHS512)

// 	claims := token.Claims.(jwt.MapClaims)
// 	claims["id_account"] = user_data.IdAccount
// 	claims["username"] = user_data.Username
// 	claims["email"] = user_data.Email
// 	claims["typ"] = "refresh"
// 	claims["exp"] = time.Now().Add(7 * 24 * time.Hour).Unix()

// 	claims["jti"] = uuid.New().String()

// 	t, err := token.SignedString([]byte(config.SecretKey))
// 	if err != nil {
// 		return "", err
// 	}

// 	err = database.RedisDb.Set(database.RedisCtx, "refresh:"+user_data.IdAccount, t, 7*24*time.Hour).Err()
// 	if err != nil {
// 		return "", err
// 	}

// 	return t, nil
// }

func IsTokenBlacklisted(jti string) bool {
	val, err := database.RedisDb.Get(database.RedisCtx, "blacklist:"+jti).Result()
	if err == redis.Nil {
		return false
	}
	if err != nil {
		return true
	}

	return val == "1"
}

func BlacklistToken(jti string) error {
	err := database.RedisDb.Set(database.RedisCtx, "blacklist:"+jti, "1", time.Hour*24).Err()
	if err != nil {
		return err
	}
	return nil
}
