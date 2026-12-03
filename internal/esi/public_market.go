package esi

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"aura-forge/internal/domain"
)

// PublicMarketClient implements domain.MarketDataProvider using unauthenticated EVE Public ESI endpoints.
type PublicMarketClient struct {
	client *Client
}

// NewPublicMarketClient creates a new PublicMarketClient.
func NewPublicMarketClient(client *Client) *PublicMarketClient {
	return &PublicMarketClient{client: client}
}

// IsInDowntime reports whether the underlying ESI client recently detected CCP Daily Downtime.
func (p *PublicMarketClient) IsInDowntime() (bool, string) {
	if p == nil || p.client == nil {
		return false, ""
	}
	return p.client.IsInDowntime()
}

type esiUniverseIDsResponse struct {
	InventoryTypes []struct {
		ID   int32  `json:"id"`
		Name string `json:"name"`
	} `json:"inventory_types"`
}

// ResolveTypeIDs resolves EVE item names to official type_id values via POST /universe/ids/.
func (p *PublicMarketClient) ResolveTypeIDs(ctx context.Context, names []string) (map[string]int32, error) {
	cleaned := make([]string, 0, len(names))
	seen := make(map[string]struct{}, len(names))
	for _, n := range names {
		trimmed := strings.TrimSpace(n)
		if trimmed == "" {
			continue
		}
		if _, exists := seen[trimmed]; !exists {
			seen[trimmed] = struct{}{}
			cleaned = append(cleaned, trimmed)
		}
	}

	result := make(map[string]int32)
	if len(cleaned) == 0 {
		return result, nil
	}

	body, err := p.client.DoPost(ctx, "/universe/ids/?datasource=tranquility", cleaned)
	if err != nil {
		return nil, fmt.Errorf("resolving type IDs: %w", err)
	}

	var parsed esiUniverseIDsResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("decoding universe/ids response: %w", err)
	}

	for _, t := range parsed.InventoryTypes {
		result[t.Name] = t.ID
	}

	return result, nil
}

type esiMarketOrder struct {
	OrderID      int64   `json:"order_id"`
	TypeID       int32   `json:"type_id"`
	LocationID   int64   `json:"location_id"`
	SystemID     int32   `json:"system_id"`
	Price        float64 `json:"price"`
	VolumeRemain int     `json:"volume_remain"`
	IsBuyOrder   bool    `json:"is_buy_order"`
}

// GetJitaPrices fetches live lowest sell and highest buy prices in Jita 4-4 (The Forge) for each type_id,
// using cache-first PostgreSQL esi_cache + singleflight and bounded concurrency (max 4 workers) for fast cold loads.
func (p *PublicMarketClient) GetJitaPrices(ctx context.Context, typeIDs []int32) (map[int32]domain.JitaPrice, error) {
	prices := make(map[int32]domain.JitaPrice, len(typeIDs))
	if len(typeIDs) == 0 {
		return prices, nil
	}

	// Deduplicate valid typeIDs
	unique := make([]int32, 0, len(typeIDs))
	seen := make(map[int32]struct{}, len(typeIDs))
	for _, id := range typeIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			unique = append(unique, id)
		}
	}

	const maxWorkers = 4
	sem := make(chan struct{}, maxWorkers)
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	now := time.Now()

	for _, id := range unique {
		wg.Add(1)
		go func(typeID int32) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				mu.Lock()
				if firstErr == nil {
					firstErr = ctx.Err()
				}
				mu.Unlock()
				return
			}

			jp, err := p.fetchSingleJitaPrice(ctx, typeID, now)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			prices[typeID] = jp
		}(id)
	}

	wg.Wait()
	if firstErr != nil && len(prices) == 0 {
		return nil, firstErr
	}
	return prices, nil
}

func (p *PublicMarketClient) fetchSingleJitaPrice(ctx context.Context, typeID int32, now time.Time) (domain.JitaPrice, error) {
	pathPage1 := fmt.Sprintf("/markets/%d/orders/?datasource=tranquility&order_type=all&type_id=%d&page=1", TheForgeRegionID, typeID)
	body, hdrs, err := p.client.DoGetWithHeaders(ctx, pathPage1, "", true)
	if err != nil {
		return domain.JitaPrice{}, fmt.Errorf("fetching Jita orders for type %d: %w", typeID, err)
	}

	var allOrders []esiMarketOrder
	if err := json.Unmarshal(body, &allOrders); err != nil {
		return domain.JitaPrice{}, fmt.Errorf("decoding market orders for type %d: %w", typeID, err)
	}

	totalPages := 1
	if hdrs != nil {
		if rawPages := strings.TrimSpace(hdrs.Get("X-Pages")); rawPages != "" {
			if n, pErr := strconv.Atoi(rawPages); pErr == nil && n > 1 {
				totalPages = n
			}
		}
	}
	if totalPages > MaxOrderPages {
		totalPages = MaxOrderPages
	}

	for page := 2; page <= totalPages; page++ {
		select {
		case <-ctx.Done():
			return domain.JitaPrice{}, ctx.Err()
		default:
		}
		pagePath := fmt.Sprintf("/markets/%d/orders/?datasource=tranquility&order_type=all&type_id=%d&page=%d", TheForgeRegionID, typeID, page)
		pageBody, _, pErr := p.client.DoGetWithHeaders(ctx, pagePath, "", true)
		if pErr != nil {
			break
		}
		var pageOrders []esiMarketOrder
		if uErr := json.Unmarshal(pageBody, &pageOrders); uErr == nil {
			allOrders = append(allOrders, pageOrders...)
		}
	}

	return aggregateJitaOrders(typeID, allOrders, now), nil
}

func aggregateJitaOrders(typeID int32, orders []esiMarketOrder, now time.Time) domain.JitaPrice {
	// Prefer Jita 4-4 / Jita solar system orders; fallback to all The Forge orders if none in Jita
	jitaOrders := make([]esiMarketOrder, 0, len(orders))
	for _, o := range orders {
		if o.LocationID == Jita44StationID || o.SystemID == JitaSolarSystemID {
			jitaOrders = append(jitaOrders, o)
		}
	}
	target := jitaOrders
	if len(target) == 0 {
		target = orders
	}

	lowestSell := math.MaxFloat64
	highestBuy := 0.0
	sellCount := 0
	buyCount := 0

	for _, o := range target {
		if o.IsBuyOrder {
			buyCount++
			if o.Price > highestBuy {
				highestBuy = o.Price
			}
		} else {
			sellCount++
			if o.Price < lowestSell {
				lowestSell = o.Price
			}
		}
	}

	if sellCount == 0 {
		lowestSell = 0
	}

	return domain.JitaPrice{
		TypeID:          typeID,
		LowestSell:      domain.RoundISK(lowestSell),
		HighestBuy:      domain.RoundISK(highestBuy),
		SellOrdersCount: sellCount,
		BuyOrdersCount:  buyCount,
		UpdatedTime:     now,
	}
}

type esiMarketHistoryEntry struct {
	Date       string  `json:"date"`
	Average    float64 `json:"average"`
	Highest    float64 `json:"highest"`
	Lowest     float64 `json:"lowest"`
	OrderCount int64   `json:"order_count"`
	Volume     int64   `json:"volume"`
}

// GetDailyVolume computes average daily unit volume over the last 7 and 30 days in The Forge (Jita).
func (p *PublicMarketClient) GetDailyVolume(ctx context.Context, typeID int32) (float64, float64, error) {
	if typeID <= 0 {
		return 0, 0, fmt.Errorf("invalid type_id: %d", typeID)
	}

	path := fmt.Sprintf("/markets/%d/history/?datasource=tranquility&type_id=%d", TheForgeRegionID, typeID)
	body, err := p.client.DoGet(ctx, path, "", true)
	if err != nil {
		return 0, 0, fmt.Errorf("fetching market history for type %d: %w", typeID, err)
	}

	var history []esiMarketHistoryEntry
	if err := json.Unmarshal(body, &history); err != nil {
		return 0, 0, fmt.Errorf("decoding market history for type %d: %w", typeID, err)
	}

	if len(history) == 0 {
		return 0, 0, nil
	}

	avg7 := averageLastNDays(history, 7)
	avg30 := averageLastNDays(history, 30)
	return domain.RoundISK(avg7), domain.RoundISK(avg30), nil
}

func averageLastNDays(history []esiMarketHistoryEntry, days int) float64 {
	if len(history) == 0 || days <= 0 {
		return 0
	}
	start := len(history) - days
	if start < 0 {
		start = 0
	}
	slice := history[start:]
	var total int64
	for _, entry := range slice {
		total += entry.Volume
	}
	return float64(total) / float64(len(slice))
}

type esiIndustrySystem struct {
	SolarSystemID int32 `json:"solar_system_id"`
	CostIndices   []struct {
		Activity  string  `json:"activity"`
		CostIndex float64 `json:"cost_index"`
	} `json:"cost_indices"`
}

// GetSystemCostIndex fetches manufacturing, invention, and other activity cost indices for a solar system.
func (p *PublicMarketClient) GetSystemCostIndex(ctx context.Context, solarSystemID int32) (map[string]float64, error) {
	if solarSystemID <= 0 {
		solarSystemID = JitaSolarSystemID
	}

	body, err := p.client.DoGet(ctx, "/industry/systems/?datasource=tranquility", "", true)
	if err != nil {
		return nil, fmt.Errorf("fetching industry systems: %w", err)
	}

	var systems []esiIndustrySystem
	if err := json.Unmarshal(body, &systems); err != nil {
		return nil, fmt.Errorf("decoding industry systems: %w", err)
	}

	indices := make(map[string]float64)
	for _, sys := range systems {
		if sys.SolarSystemID == solarSystemID {
			for _, ci := range sys.CostIndices {
				indices[ci.Activity] = ci.CostIndex
			}
			return indices, nil
		}
	}

	return indices, fmt.Errorf("solar system %d not found in ESI industry systems", solarSystemID)
}

type esiGlobalMarketPrice struct {
	TypeID        int32   `json:"type_id"`
	AveragePrice  float64 `json:"average_price"`
	AdjustedPrice float64 `json:"adjusted_price"`
}

// GetGlobalMarketPrices fetches the entire New Eden item price list (~15,000 items) in a SINGLE
// cached Public ESI request (GET /markets/prices/), strictly honoring Expires/ETag/304 and rate limits.
func (p *PublicMarketClient) GetGlobalMarketPrices(ctx context.Context) ([]domain.GlobalMarketPrice, error) {
	body, err := p.client.DoGet(ctx, "/markets/prices/?datasource=tranquility", "", true)
	if err != nil {
		return nil, fmt.Errorf("fetching global market prices: %w", err)
	}

	var parsed []esiGlobalMarketPrice
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("decoding global market prices: %w", err)
	}

	out := make([]domain.GlobalMarketPrice, 0, len(parsed))
	for _, row := range parsed {
		if row.TypeID <= 0 {
			continue
		}
		out = append(out, domain.GlobalMarketPrice{
			TypeID:        row.TypeID,
			AveragePrice:  row.AveragePrice,
			AdjustedPrice: row.AdjustedPrice,
		})
	}
	return out, nil
}

type esiUniverseNameEntry struct {
	ID       int32  `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

// ResolveTypeNames resolves up to 100 EVE type_ids into human-readable names in a single POST /universe/names/ call.
func (p *PublicMarketClient) ResolveTypeNames(ctx context.Context, typeIDs []int32) (map[int32]string, error) {
	unique := make([]int32, 0, len(typeIDs))
	seen := make(map[int32]struct{}, len(typeIDs))
	for _, id := range typeIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			unique = append(unique, id)
			if len(unique) >= 100 {
				break
			}
		}
	}

	out := make(map[int32]string, len(unique))
	if len(unique) == 0 {
		return out, nil
	}

	body, err := p.client.DoPost(ctx, "/universe/names/?datasource=tranquility", unique)
	if err != nil {
		return nil, fmt.Errorf("resolving type names: %w", err)
	}

	var entries []esiUniverseNameEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		return nil, fmt.Errorf("decoding universe/names response: %w", err)
	}
	for _, e := range entries {
		if e.ID > 0 && e.Name != "" {
			out[e.ID] = e.Name
		}
	}
	return out, nil
}
