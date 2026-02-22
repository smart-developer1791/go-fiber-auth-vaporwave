package main

import (
	"log"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/template/html/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint      `gorm:"primarykey"`
	Email     string    `gorm:"uniqueIndex;size:255"`
	Phone     string    `gorm:"size:20"`
	Password  string    `gorm:"size:255"`
	CreatedAt time.Time
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type AuthResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message,omitempty"`
	Errors  []ValidationError `json:"errors,omitempty"`
	Redirect string           `json:"redirect,omitempty"`
}

var (
	db    *gorm.DB
	store *session.Store
)

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("vaporwave_auth.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	db.AutoMigrate(&User{})
	seedDefaultUser()

	store = session.New(session.Config{
		Expiration:     24 * time.Hour,
		CookieHTTPOnly: true,
		CookieSecure:   false,
	})

	engine := html.New("./templates", ".html")
	engine.Reload(true)

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	app.Use(logger.New())

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/login")
	})

	app.Get("/login", guestOnly, func(c *fiber.Ctx) error {
		return c.Render("login", fiber.Map{})
	})

	app.Get("/register", guestOnly, func(c *fiber.Ctx) error {
		return c.Render("register", fiber.Map{})
	})

	app.Get("/dashboard", authRequired, func(c *fiber.Ctx) error {
		sess, _ := store.Get(c)
		email := sess.Get("email")
		return c.Render("dashboard", fiber.Map{
			"email": email,
		})
	})

	app.Post("/api/login", handleLogin)
	app.Post("/api/register", handleRegister)
	app.Post("/api/validate", handleValidation)
	app.Post("/api/logout", handleLogout)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("🌴 Vaporwave Auth running on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func seedDefaultUser() {
	var count int64
	db.Model(&User{}).Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("demo1234"), bcrypt.DefaultCost)
		defaultUser := User{
			Email:    "demo@vaporwave.io",
			Phone:    "+1 (555) 867-5309",
			Password: string(hashedPassword),
		}
		db.Create(&defaultUser)
		log.Println("✨ Default user created: demo@vaporwave.io / demo1234")
	}
}

func guestOnly(c *fiber.Ctx) error {
	sess, _ := store.Get(c)
	if sess.Get("user_id") != nil {
		return c.Redirect("/dashboard")
	}
	return c.Next()
}

func authRequired(c *fiber.Ctx) error {
	sess, _ := store.Get(c)
	if sess.Get("user_id") == nil {
		return c.Redirect("/login")
	}
	return c.Next()
}

func handleLogin(c *fiber.Ctx) error {
	type LoginInput struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var input LoginInput
	if err := c.BodyParser(&input); err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Invalid request format",
		})
	}

	errors := validateLoginInput(input.Email, input.Password)
	if len(errors) > 0 {
		return c.JSON(AuthResponse{
			Success: false,
			Errors:  errors,
		})
	}

	var user User
	result := db.Where("email = ?", strings.ToLower(strings.TrimSpace(input.Email))).First(&user)
	if result.Error != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Errors: []ValidationError{
				{Field: "email", Message: "No account found with this email"},
			},
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Errors: []ValidationError{
				{Field: "password", Message: "Incorrect password"},
			},
		})
	}

	sess, _ := store.Get(c)
	sess.Set("user_id", user.ID)
	sess.Set("email", user.Email)
	sess.Save()

	return c.JSON(AuthResponse{
		Success:  true,
		Message:  "Welcome to the Vaporwave dimension!",
		Redirect: "/dashboard",
	})
}

func handleRegister(c *fiber.Ctx) error {
	type RegisterInput struct {
		Email           string `json:"email"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirmPassword"`
	}

	var input RegisterInput
	if err := c.BodyParser(&input); err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Invalid request format",
		})
	}

	errors := validateRegisterInput(input.Email, input.Password, input.ConfirmPassword)
	if len(errors) > 0 {
		return c.JSON(AuthResponse{
			Success: false,
			Errors:  errors,
		})
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))

	var existingUser User
	if db.Where("email = ?", email).First(&existingUser).Error == nil {
		return c.JSON(AuthResponse{
			Success: false,
			Errors: []ValidationError{
				{Field: "email", Message: "This email is already registered"},
			},
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Failed to process registration",
		})
	}

	user := User{
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := db.Create(&user).Error; err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Failed to create account",
		})
	}

	sess, _ := store.Get(c)
	sess.Set("user_id", user.ID)
	sess.Set("email", user.Email)
	sess.Save()

	return c.JSON(AuthResponse{
		Success:  true,
		Message:  "Account created! Entering the Vaporwave dimension...",
		Redirect: "/dashboard",
	})
}

func handleValidation(c *fiber.Ctx) error {
	type ValidateInput struct {
		Field string `json:"field"`
		Value string `json:"value"`
		Extra string `json:"extra,omitempty"`
	}

	var input ValidateInput
	if err := c.BodyParser(&input); err != nil {
		return c.JSON(fiber.Map{"valid": false, "message": "Invalid request"})
	}

	switch input.Field {
	case "email":
		if input.Value == "" {
			return c.JSON(fiber.Map{"valid": false, "message": "Email is required"})
		}
		if !isValidEmail(input.Value) {
			return c.JSON(fiber.Map{"valid": false, "message": "Invalid email format"})
		}
		var user User
		if db.Where("email = ?", strings.ToLower(input.Value)).First(&user).Error == nil {
			return c.JSON(fiber.Map{"valid": false, "message": "Email already registered", "exists": true})
		}
		return c.JSON(fiber.Map{"valid": true, "message": "Email available ✓"})

	case "password":
		strength, message := getPasswordStrength(input.Value)
		return c.JSON(fiber.Map{
			"valid":    strength >= 2,
			"message":  message,
			"strength": strength,
		})

	case "confirmPassword":
		if input.Value != input.Extra {
			return c.JSON(fiber.Map{"valid": false, "message": "Passwords do not match"})
		}
		return c.JSON(fiber.Map{"valid": true, "message": "Passwords match ✓"})
	}

	return c.JSON(fiber.Map{"valid": true})
}

func handleLogout(c *fiber.Ctx) error {
	sess, _ := store.Get(c)
	sess.Destroy()
	return c.JSON(AuthResponse{
		Success:  true,
		Redirect: "/login",
	})
}

func validateLoginInput(email, password string) []ValidationError {
	var errors []ValidationError

	if email == "" {
		errors = append(errors, ValidationError{Field: "email", Message: "Email is required"})
	} else if !isValidEmail(email) {
		errors = append(errors, ValidationError{Field: "email", Message: "Invalid email format"})
	}

	if password == "" {
		errors = append(errors, ValidationError{Field: "password", Message: "Password is required"})
	}

	return errors
}

func validateRegisterInput(email, password, confirmPassword string) []ValidationError {
	var errors []ValidationError

	if email == "" {
		errors = append(errors, ValidationError{Field: "email", Message: "Email is required"})
	} else if !isValidEmail(email) {
		errors = append(errors, ValidationError{Field: "email", Message: "Invalid email format"})
	}

	if password == "" {
		errors = append(errors, ValidationError{Field: "password", Message: "Password is required"})
	} else {
		strength, msg := getPasswordStrength(password)
		if strength < 2 {
			errors = append(errors, ValidationError{Field: "password", Message: msg})
		}
	}

	if confirmPassword == "" {
		errors = append(errors, ValidationError{Field: "confirmPassword", Message: "Please confirm your password"})
	} else if password != confirmPassword {
		errors = append(errors, ValidationError{Field: "confirmPassword", Message: "Passwords do not match"})
	}

	return errors
}

func isValidEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

func getPasswordStrength(password string) (int, string) {
	if len(password) < 6 {
		return 0, "Password must be at least 6 characters"
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	strength := 0
	if len(password) >= 6 {
		strength++
	}
	if len(password) >= 10 {
		strength++
	}
	if hasUpper && hasLower {
		strength++
	}
	if hasDigit {
		strength++
	}
	if hasSpecial {
		strength++
	}

	messages := []string{
		"Very weak - add more characters",
		"Weak - try adding numbers or symbols",
		"Fair - consider adding variety",
		"Strong - good password!",
		"Very strong - excellent! 🔒",
	}

	if strength > 4 {
		strength = 4
	}

	return strength, messages[strength]
}
