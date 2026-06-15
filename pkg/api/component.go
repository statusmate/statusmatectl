package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Component struct {
	UUID        *string    `json:"uuid,omitempty" tab:"UUID"`
	Name        string     `json:"name" tab:"Name"`
	Impact      ImpactType `json:"impact" tab:"Impact"`
	ID          *int       `json:"id,omitempty"`
	CreatedAt   *time.Time `json:"created_at,omitempty"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
	Index       int        `json:"index"`
	Enabled     bool       `json:"enabled"`
	Description string     `json:"description"`
	Histogram   bool       `json:"histogram"`
	StatusPage  int        `json:"status_page"`
	Uptime      string     `json:"uptime"`
	UptimeDirty bool       `json:"uptime_dirty"`
	Collapse    bool       `json:"collapse"`
	Parent      *int       `json:"parent"`
	Private     bool       `json:"private"`
	StartDate   *string    `json:"start_date,omitempty"`
}

type BatchUpdateComponent struct {
	ID    int `json:"id"`
	Index int `json:"index"`
}

func (c *Client) GetPaginatedComponents(payload PaginatedRequest) (*Paginated[Component], error) {
	queryParams := ConvertToQueryParams(payload)

	resp, err := c.Get("/api/component/", queryParams)

	if err != nil {
		return nil, errors.New("failed to perform GET request: " + err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to retrieve components: status " + resp.Status)
	}

	var components Paginated[Component]
	err = parseResponseBody(resp, &components)
	if err != nil {
		return nil, fmt.Errorf("error parsing response body: %v", err)
	}

	return &components, nil
}

// ComponentMap returns all components of a status page keyed by their numeric ID,
// for resolving AffectedComponent IDs (e.g. to component names) without per-ID requests.
func (c *Client) ComponentMap(statusPageID int) (map[int]Component, error) {
	result, err := c.GetPaginatedComponents(NewAllPaginatedRequest(PaginatedRequestFilter{"status_page": statusPageID}))
	if err != nil {
		return nil, err
	}
	m := make(map[int]Component, len(result.Results))
	for _, comp := range result.Results {
		if comp.ID != nil {
			m[*comp.ID] = comp
		}
	}
	return m, nil
}

func (c *Client) CreateComponent(component *Component) (*Component, error) {
	resp, err := c.Post("/api/component/", component)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, errors.New("failed to create component: status " + resp.Status)
	}

	var newComponent Component
	err = parseResponseBody(resp, &newComponent)
	if err != nil {
		return nil, fmt.Errorf("error parsing response body: %v", err)
	}

	return &newComponent, nil
}

func (c *Client) GetComponentByUUID(uuid string) (*Component, error) {
	// Формируем URL с параметром uuid
	url := fmt.Sprintf("/api/component/%s/", uuid)

	resp, err := c.Get(url, nil)
	if err != nil {
		return nil, errors.New("failed to perform GET request: " + err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to retrieve component: status " + resp.Status)
	}

	var component Component
	if err := parseResponseBody(resp, &component); err != nil {
		return nil, errors.New("failed to parse response body: " + err.Error())
	}

	return &component, nil
}

func (c *Client) UpdateComponent(uuid string, partial *Component) (*Component, error) {
	// Формируем URL с параметром uuid
	url := fmt.Sprintf("/api/component/%s/", uuid)

	resp, err := c.Patch(url, partial)
	if err != nil {
		return nil, errors.New("failed to perform PATCH request: " + err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to update component: status " + resp.Status)
	}

	var updatedComponent Component
	if err := parseResponseBody(resp, &updatedComponent); err != nil {
		return nil, errors.New("failed to parse response body: " + err.Error())
	}

	return &updatedComponent, nil
}

func (c *Client) BatchUpdateComponent(partial []BatchUpdateComponent) (*Component, error) {
	resp, err := c.Post("/api/component/batch_update/", partial)
	if err != nil {
		return nil, errors.New("failed to perform PATCH request: " + err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("failed to update component: status " + resp.Status)
	}

	var updatedComponent Component
	if err := parseResponseBody(resp, &updatedComponent); err != nil {
		return nil, errors.New("failed to parse response body: " + err.Error())
	}

	return &updatedComponent, nil
}

func (c *Client) DeleteComponent(uuid string) error {
	// Формируем URL с параметром uuid
	url := fmt.Sprintf("/api/component/%s/", uuid)

	resp, err := c.Delete(url)
	if err != nil {
		return errors.New("failed to perform DELETE request: " + err.Error())
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return errors.New("failed to delete component: status " + resp.Status)
	}

	return nil
}

// ComponentEntry is a flattened component with an indented display name for UI lists.
type ComponentEntry struct {
	Component Component
	Display   string
}

// FlattenComponentTree returns components in depth-first order with Display indented by hierarchy level.
func FlattenComponentTree(components []Component) []ComponentEntry {
	children := make(map[int][]Component)
	var roots []Component
	for _, c := range components {
		if c.Parent == nil {
			roots = append(roots, c)
		} else {
			children[*c.Parent] = append(children[*c.Parent], c)
		}
	}

	var result []ComponentEntry
	var flatten func(comps []Component, indent string)
	flatten = func(comps []Component, indent string) {
		for _, c := range comps {
			result = append(result, ComponentEntry{Component: c, Display: indent + c.Name})
			if c.ID != nil {
				if kids, ok := children[*c.ID]; ok {
					flatten(kids, indent+"  ")
				}
			}
		}
	}
	flatten(roots, "")
	return result
}

// BuildComponentsEditorFooter builds a commented component list appended to editor templates.
func BuildComponentsEditorFooter(components []Component) string {
	if len(components) == 0 {
		return ""
	}

	children := make(map[int][]Component)
	var roots []Component
	for _, c := range components {
		if c.Parent == nil {
			roots = append(roots, c)
		} else {
			children[*c.Parent] = append(children[*c.Parent], c)
		}
	}

	var sb strings.Builder
	sb.WriteString("\n# Доступные компоненты:\n")

	var write func(comps []Component, indent string)
	write = func(comps []Component, indent string) {
		for _, c := range comps {
			sb.WriteString(fmt.Sprintf("#%s- %s\n", indent, c.Name))
			if c.ID != nil {
				if kids, ok := children[*c.ID]; ok {
					write(kids, indent+"  ")
				}
			}
		}
	}
	write(roots, " ")

	return sb.String()
}
