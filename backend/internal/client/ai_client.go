package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path/filepath"
	"strings"
	"time"
	"math"

	"github.com/abidalfrz/math-handwritten/internal/domain"
)

type fastAPIClient struct {
	baseURL string
	httpClient *http.Client
}

func NewAIClient(baseURL string, timeout time.Duration) domain.AIClient {
	return &fastAPIClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *fastAPIClient) Predict(ctx context.Context, filename string, file io.Reader) (*domain.AIResponse, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filepath.Base(filename)))
	h.Set("Content-Type", detectContentType(filename))

	part, err := writer.CreatePart(h)
	if err != nil {
		return nil, fmt.Errorf("client.Predict create part: %w", err)
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("client.Predict copy file: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("client.Predict close writer: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, &body)
	if err != nil {
		return nil, fmt.Errorf("client.Predict new request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrAIServiceFailed, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%w: status=%d body=%s", domain.ErrAIServiceFailed, resp.StatusCode, string(respBody))
	}

	var aiResp domain.AIResponse
	if err := json.NewDecoder(resp.Body).Decode(&aiResp); err != nil {
		return nil, fmt.Errorf("client.Predict decode response: %w", err)
	}

	ratio := math.Pow(10, float64(4))
	aiResp.Confidence = math.Round(aiResp.Confidence*ratio) / ratio
	
	return &aiResp, nil
}

func detectContentType(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	default:
		return "image/png"
	}
}
