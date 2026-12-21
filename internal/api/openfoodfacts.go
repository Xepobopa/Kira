package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

var ErrProductNotFound = errors.New("Open Food Facts: product not found")

// HTTPError preserves upstream failures, including rate-limit retry guidance.
// The service does not retry requests automatically.
type HTTPError struct {
	StatusCode int
	RetryAfter string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("Open Food Facts: HTTP %d", e.StatusCode)
}

// OpenFoodFacts performs read-only product lookups; it never accesses a database.
type OpenFoodFacts struct {
	client     *http.Client
	userAgent  string
	productURL string
	searchURL  string
}

// NewOpenFoodFacts requires an app-identifying User-Agent, preferably including
// contact information. Reads need no API key. A nil client uses a 20s timeout;
// a supplied client's transport and timeout remain the caller's responsibility.
func NewOpenFoodFacts(userAgent string, client *http.Client) (*OpenFoodFacts, error) {
	if strings.TrimSpace(userAgent) == "" {
		return nil, errors.New("Open Food Facts requires an identifying User-Agent")
	}
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	return &OpenFoodFacts{
		client: client, userAgent: userAgent,
		productURL: "https://world.openfoodfacts.org/api/v3/product/",
		searchURL:  "https://search.openfoodfacts.org/search",
	}, nil
}

// GetByBarcode preserves leading zeroes; Open Food Facts handles normalization.
func (s *OpenFoodFacts) GetByBarcode(ctx context.Context, barcode string) (*Product, error) {
	barcode = strings.TrimSpace(barcode)
	if barcode == "" {
		return nil, errors.New("barcode must not be blank")
	}
	for _, digit := range barcode {
		if digit < '0' || digit > '9' {
			return nil, errors.New("barcode must contain only digits")
		}
	}
	var response struct {
		Status  string      `json:"status"`
		Product *offProduct `json:"product"`
		Result  struct {
			ID string `json:"id"`
		} `json:"result"`
	}
	query := url.Values{"fields": {"code,product_name,nutriments"}}
	if err := s.get(ctx, s.productURL+barcode, query, &response); err != nil {
		var upstream *HTTPError
		if errors.As(err, &upstream) && upstream.StatusCode == http.StatusNotFound {
			return nil, ErrProductNotFound
		}
		return nil, err
	}
	if response.Result.ID == "product_not_found" {
		return nil, ErrProductNotFound
	}
	if response.Status != "success" && response.Status != "success_with_warnings" {
		return nil, fmt.Errorf("Open Food Facts lookup failed: %s (%s)", response.Status, response.Result.ID)
	}
	if response.Product == nil {
		return nil, errors.New("Open Food Facts lookup returned no product")
	}
	product := response.Product.product()
	return &product, nil
}

// Search uses Search-a-licious full-text search, not v2's filter-only search.
// Page numbers start at 1. Incomplete products are retained with nil nutrients.
func (s *OpenFoodFacts) Search(ctx context.Context, text string, page, pageSize int) (SearchResult, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return SearchResult{}, errors.New("search text must not be blank")
	}
	if page < 1 || pageSize < 1 {
		return SearchResult{}, errors.New("page and page size must be positive")
	}
	query := url.Values{
		"q": {text}, "page": {strconv.Itoa(page)}, "page_size": {strconv.Itoa(pageSize)},
		"fields": {"code", "product_name", "nutriments"},
	}
	var response struct {
		Hits         []offProduct `json:"hits"`
		Page         int          `json:"page"`
		PageSize     int          `json:"page_size"`
		PageCount    int          `json:"page_count"`
		Count        int          `json:"count"`
		IsCountExact bool         `json:"is_count_exact"`
		TimedOut     bool         `json:"timed_out"`
		Errors       []struct {
			Title string `json:"title"`
		} `json:"errors"`
	}
	if err := s.get(ctx, s.searchURL, query, &response); err != nil {
		return SearchResult{}, err
	}
	if len(response.Errors) != 0 {
		return SearchResult{}, fmt.Errorf("Open Food Facts search failed: %s", response.Errors[0].Title)
	}
	if response.Hits == nil {
		return SearchResult{}, errors.New("Open Food Facts search returned no hits field")
	}
	out := SearchResult{
		Products: make([]Product, len(response.Hits)), Page: response.Page, PageSize: response.PageSize,
		PageCount: response.PageCount, Count: response.Count, IsCountExact: response.IsCountExact,
		TimedOut: response.TimedOut,
	}
	for i := range response.Hits {
		out.Products[i] = response.Hits[i].product()
	}
	return out, nil
}

func (s *OpenFoodFacts) get(ctx context.Context, endpoint string, query url.Values, target any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return fmt.Errorf("Open Food Facts request: %w", err)
	}
	req.Header.Set("User-Agent", s.userAgent)
	req.Header.Set("Accept", "application/json")
	response, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("Open Food Facts request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return &HTTPError{StatusCode: response.StatusCode, RetryAfter: response.Header.Get("Retry-After")}
	}
	if err := json.NewDecoder(response.Body).Decode(target); err != nil {
		return fmt.Errorf("Open Food Facts response: %w", err)
	}
	return nil
}

type offProduct struct {
	Code       *string `json:"code"`
	Name       string  `json:"product_name"`
	Nutriments struct {
		Kcal    *offNumber `json:"energy-kcal_100g"`
		KJ      *offNumber `json:"energy-kj_100g"`
		Protein *offNumber `json:"proteins_100g"`
		Fat     *offNumber `json:"fat_100g"`
		Carbs   *offNumber `json:"carbohydrates_100g"`
	} `json:"nutriments"`
}

func (p *offProduct) product() Product {
	out := Product{
		Title: p.Name, Barcode: p.Code, Source: "openfoodfacts",
		KcalPer100g: (*float64)(p.Nutriments.Kcal), ProteinPer100g: (*float64)(p.Nutriments.Protein),
		FatPer100g: (*float64)(p.Nutriments.Fat), CarbsPer100g: (*float64)(p.Nutriments.Carbs),
	}
	if out.KcalPer100g == nil && p.Nutriments.KJ != nil {
		kcal := float64(*p.Nutriments.KJ) / 4.184
		out.KcalPer100g = &kcal
	}
	return out
}

// OFF may encode nutrient values as JSON numbers or numeric strings.
type offNumber float64

func (n *offNumber) UnmarshalJSON(data []byte) error {
	text := string(data)
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return err
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return errors.New("nutrient value must be finite")
	}
	*n = offNumber(value)
	return nil
}
