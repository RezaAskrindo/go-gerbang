package handlers

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"go-gerbang/types"

	"github.com/fsnotify/fsnotify"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

func ParseBody(c fiber.Ctx, body any) error {
	if err := c.Bind().Body(body); err != nil {
		return BadRequestErrorResponse(c, fmt.Errorf("failed To Parse Body"))
	}

	return nil
}

func StructToMap(item any) map[string]any {
	res := map[string]any{}
	if item == nil {
		return res
	}
	v := reflect.TypeOf(item)
	reflectValue := reflect.ValueOf(item)
	reflectValue = reflect.Indirect(reflectValue)

	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	for i := 0; i < v.NumField(); i++ {
		tag := v.Field(i).Tag.Get("json")
		field := reflectValue.Field(i).Interface()
		if tag != "" && tag != "-" {
			if v.Field(i).Type.Kind() == reflect.Struct {
				res[tag] = StructToMap(field)
			} else {
				res[tag] = field
			}
		}
	}
	return res
}

//	func RandomString(length int) string {
//		const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-"
//		b := make([]byte, length)
//		for i := range b {
//			idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
//			b[i] = letters[idx.Int64()]
//		}
//		return string(b)
//	}
func RandomString(length int, randomType *string) (string, error) {
	// Default to string if type not defined
	if randomType == nil {
		defaultType := "string"
		randomType = &defaultType
	}

	var charset string
	switch *randomType {
	case "number":
		charset = "0123456789"
	case "alphanumeric":
		charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	case "string":
		fallthrough
	default:
		charset = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-"
	}

	b := make([]byte, length)
	for i := range b {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", fmt.Errorf("failed to generate random string: %w", err)
		}
		b[i] = charset[idx.Int64()]
	}

	return string(b), nil
}

func RandomStringV1(length int) string {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		RandomString(length, nil)
	}
	str := base64.RawURLEncoding.EncodeToString(b)
	str = strings.ReplaceAll(str, "_", "-")
	return str
}

// CONVERT
func StringToInt(stringData string) int {
	n, err := strconv.Atoi(stringData)
	if err != nil {
		return 0
	}
	return n
}

func StringToFloat64(stringData string) float64 {
	n, err := strconv.ParseFloat(stringData, 64)
	if err != nil {
		return 0
	}
	return n
}

var (
	MapMicroServiceMutex sync.RWMutex
	MapMicroService      *types.ConfigServices
)

func LoadConfig(filename string) (*types.ConfigServices, error) {
	file, err := os.Open(filename)
	if err != nil {
		if os.IsNotExist(err) {
			// create parent directories if they don't exist
			dir := filepath.Dir(filename)
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, fmt.Errorf("could not create config directory: %w", err)
			}

			// create the file with a default config
			defaultConfig := &types.ConfigServices{} // fill with sensible defaults if needed

			newFile, err := os.Create(filename)
			if err != nil {
				return nil, fmt.Errorf("could not create config file: %w", err)
			}
			defer newFile.Close()

			encoder := json.NewEncoder(newFile)
			encoder.SetIndent("", "  ")
			if err := encoder.Encode(defaultConfig); err != nil {
				return nil, fmt.Errorf("could not write default config: %w", err)
			}

			return defaultConfig, nil
		}

		return nil, fmt.Errorf("could not open config file: %w", err)
	}
	defer file.Close()

	var config types.ConfigServices
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&config); err != nil {
		return nil, fmt.Errorf("could not decode config file: %w", err)
	}

	return &config, nil
}

func WatchConfigFile(filename string) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		panic(err)
	}
	defer watcher.Close()

	err = watcher.Add(filename)
	if err != nil {
		panic(err)
	}

	for {
		select {
		case event := <-watcher.Events:
			// Only reload if the file was written to
			if event.Op&(fsnotify.Write|fsnotify.Create) != 0 {
				// fmt.Println("Config file changed, reloading...")
				cfg, err := LoadConfig(filename)
				if err != nil {
					// fmt.Println("Error reloading config:", err)
					continue
				}
				MapMicroServiceMutex.Lock()
				MapMicroService = cfg
				MapMicroServiceMutex.Unlock()
				// fmt.Println("Config reloaded successfully")
			}
		case err := <-watcher.Errors:
			fmt.Println("Watcher error:", err)
		}
	}
}

func SaveConfig(filename string, config *types.ConfigServices) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return err
	}

	return nil
}

// Response
type SuccessStruct struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	Total   *int64 `json:"total"`
}

type ErrorStruct struct {
	Message any  `json:"message"`
	Status  bool `json:"status"`
	Code    int  `json:"code"`
}

func SuccessResponse(c fiber.Ctx, status bool, message string, data any, total *int64) error {
	return c.Status(fiber.StatusOK).JSON(&SuccessStruct{
		Status:  status,
		Message: message,
		Data:    data,
		Total:   total,
	})
}

func BadRequestErrorResponse(c fiber.Ctx, err error) error {
	return c.Status(fiber.StatusBadRequest).JSON(&ErrorStruct{
		Message: err.Error(),
		Status:  false,
		Code:    fiber.StatusBadRequest,
	})
}

func ConflictErrorResponse(c fiber.Ctx, err error) error {
	return c.Status(fiber.StatusConflict).JSON(&ErrorStruct{
		Message: err.Error(),
		Status:  false,
		Code:    fiber.StatusConflict,
	})
}

func InternalServerErrorResponse(c fiber.Ctx, err error) error {
	return c.Status(fiber.StatusInternalServerError).JSON(&ErrorStruct{
		Message: err.Error(),
		Status:  false,
		Code:    fiber.StatusInternalServerError,
	})
}

func UnauthorizedErrorResponse(c fiber.Ctx, err error) error {
	return c.Status(fiber.StatusUnauthorized).JSON(&ErrorStruct{
		Message: err.Error(),
		Status:  false,
		Code:    fiber.StatusUnauthorized,
	})
}

func ForbiddenErrorResponse(c fiber.Ctx, err error) error {
	return c.Status(fiber.StatusForbidden).JSON(&ErrorStruct{
		Message: err.Error(),
		Status:  false,
		Code:    fiber.StatusForbidden,
	})
}

func UnprocessableEntityErrorResponse(c fiber.Ctx, err error) error {
	return c.Status(fiber.StatusUnprocessableEntity).JSON(&ErrorStruct{
		Message: err.Error(),
		Status:  false,
		Code:    fiber.StatusUnprocessableEntity,
	})
}

func NotFoundErrorResponse(c fiber.Ctx, err error) error {
	return c.Status(fiber.StatusNotFound).JSON(&ErrorStruct{
		Message: err.Error(),
		Status:  false,
		Code:    404,
	})
}

var validate = validator.New()

func ValidateStruct(data any) map[string]map[string]any {
	errors := make(map[string]map[string]any)

	tagDescriptionValidation := map[string]string{
		"required": "Tidak Boleh Kosong",
		"email":    "Harus Email",
	}

	err := validate.Struct(data)
	if err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			errors[LowerFirstCase(err.StructField())] = map[string]any{
				"invalid": true,
				"desc":    tagDescriptionValidation[err.Tag()],
				"descRaw": err.Tag(),
			}
		}
	}

	if len(errors) == 0 {
		return nil
	}

	return errors
}

func LowerFirstCase(str string) string {
	if str == "" {
		return ""
	}
	return strings.ToLower(string(str[0])) + str[1:]
}

func BuildURL(baseURL string, queryParams map[string]string) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}

	params := url.Values{}
	for k, v := range queryParams {
		params.Set(k, v)
	}

	encoded := params.Encode()
	// Replace + with %20 for spaces if desired
	encoded = strings.ReplaceAll(encoded, "+", "%20")
	u.RawQuery = encoded

	return u.String(), nil
}

func StringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// type ScriptExecutor struct {
// 	FilePath string
// }

// func (s *ScriptExecutor) Execute() (string, error) {
// 	cmd := exec.Command("bash", s.FilePath)
// 	output, err := cmd.CombinedOutput()
// 	return string(output), err
// }

// func ExecuteScript(scriptPath, workDir string) error {
// 	var cmd *exec.Cmd

// 	if runtime.GOOS == "windows" {
// 		// Windows: use cmd.exe
// 		cmd = exec.Command("cmd.exe", "/C", scriptPath)
// 		cmd.Dir = workDir
// 	} else {
// 		// Linux/Unix: use bash
// 		cmd = exec.Command("bash", scriptPath)
// 		cmd.Dir = workDir
// 	}

// 	// Load environment from .env
// 	cmd.Env = os.Environ()

// 	output, err := cmd.CombinedOutput()
// 	if err != nil {
// 		// Log error (you can send to your logging service)
// 		log.Printf("Script execution error: %v\nOutput: %s\n", err, string(output))
// 		return err
// 	}

// 	return nil
// }

func ExtractEmailAddrs(listEmail types.ListEmail) []string {
	var emailAddrs []string
	for _, email := range listEmail.Emails {
		emailAddrs = append(emailAddrs, email.EmailAddr)
	}
	return emailAddrs
}

func ResolveScriptForOS(base string) (scriptPath, workDir string, err error) {
	var candidate string
	switch runtime.GOOS {
	case "windows":
		if _, statErr := os.Stat(base + ".ps1"); statErr == nil {
			candidate = base + ".ps1"
		} else if _, statErr := os.Stat(base + ".bat"); statErr == nil {
			candidate = base + ".bat"
		} else {
			return "", "", fmt.Errorf("no .ps1 or .bat found for %s", base)
		}
	default: // linux, darwin
		candidate = base + ".sh"
		if _, statErr := os.Stat(candidate); statErr != nil {
			return "", "", statErr
		}
	}
	return candidate, filepath.Dir(candidate), nil
}

func ExecuteScript(scriptPath, workDir string) error {
	var cmd *exec.Cmd

	switch strings.ToLower(filepath.Ext(scriptPath)) {
	case ".sh":
		cmd = exec.Command("/bin/sh", scriptPath)
	case ".ps1":
		cmd = exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
	case ".bat", ".cmd":
		cmd = exec.Command("cmd", "/C", scriptPath)
	default:
		return fmt.Errorf("unsupported script type: %s", scriptPath)
	}

	cmd.Dir = workDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, output)
	}
	log.Printf("script %s output: %s", scriptPath, output)
	return nil
}

// func MaxBodySize(max int) fiber.Handler {
// 	return func(c fiber.Ctx) error {
// 		if contentLength := c.Request().Header.ContentLength(); contentLength > max {
// 			return c.Status(fiber.StatusInternalServerError).JSON(&ErrorStruct{
// 				Message: fmt.Sprintf("file request too large: Content-Length %d bytes exceeds max of %d bytes", contentLength, max),
// 				Status:  false,
// 				Code:    fiber.StatusInternalServerError,
// 			})
// 		}

// 		if len(c.Body()) > max {
// 			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(&ErrorStruct{
// 				Message: fmt.Sprintf("file request too large: body size %d bytes exceeds max of %d bytes", len(c.Body()), max),
// 				Status:  false,
// 				Code:    fiber.StatusRequestEntityTooLarge,
// 			})
// 		}

// 		return c.Next()
// 	}
// }

func LimitBody(max int64) fiber.Handler {
	return func(c fiber.Ctx) error {
		rq := c.Request()
		var size int64
		if rq.IsBodyStream() {
			cl := rq.Header.ContentLength() // -1 = chunked, unknown
			if cl < 0 {
				return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
					"code": 413, "status": false, "message": "Content-Length required"})
			}
			size = int64(cl)
		} else {
			size = int64(len(rq.Body()))
		}
		if size > max {
			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
				"code": 413, "status": false,
				"message": fmt.Sprintf("request too large: %d bytes exceeds max of %d bytes", size, max)})
		}
		return c.Next()
	}
}

type KillResult struct {
	PID     int    `json:"pid"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func Kill(pid int) (*KillResult, error) {
	if pid <= 1 {
		return nil, fmt.Errorf("invalid or protected PID: %d", pid)
	}

	if pid == os.Getpid() {
		return nil, fmt.Errorf("cannot kill the server process")
	}

	proc, err := os.FindProcess(pid)
	if err != nil {
		return nil, fmt.Errorf("process %d not found: %w", pid, err)
	}

	if err := proc.Kill(); err != nil {
		return nil, fmt.Errorf("failed to kill process %d: %w", pid, err)
	}

	return &KillResult{
		PID:     pid,
		Success: true,
		Message: "Process terminated successfully",
	}, nil
}
