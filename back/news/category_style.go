package news

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/SolaireFR/gosvelte/gosvelte-core/database"
	httperror "github.com/SolaireFR/gosvelte/gosvelte-core/error"
)

const (
	defaultCategoryIcon   = "tag"
	defaultCategoryColor  = "#64748b"
	maxCategoryIconLength = 32
	defaultStylesSeedKey  = "default_category_styles"
	hexColorLength        = 7
)

var defaultCategoryStyles = []CategoryStyle{
	{Label: "IA", Icon: "sparkles", Color: "#7c3aed"},
	{Label: "Développement", Icon: "code", Color: "#2563eb"},
	{Label: "Sécurité", Icon: "shield", Color: "#dc2626"},
	{Label: "Cloud & DevOps", Icon: "cloud", Color: "#0284c7"},
	{Label: "Web", Icon: "globe", Color: "#0d9488"},
	{Label: "Données", Icon: "database", Color: "#d97706"},
	{Label: "Système & Réseau", Icon: "settings", Color: "#4f46e5"},
	{Label: "Hardware", Icon: "cpu", Color: "#65a30d"},
	{Label: "Économie", Icon: "chart", Color: "#059669"},
	{Label: "Science", Icon: "flask", Color: "#db2777"},
}

var categoryIconPalette = []string{
	"sparkles", "code", "shield", "cloud", "globe", "database", "settings", "cpu", "chart", "flask",
	"terminal", "zap", "book", "lock", "star", "bell", "smartphone", "car", "gamepad", "radio",
	"leaf", "briefcase", "compass", "rocket", "layers", "wrench", "newspaper", "tag",
}

var categoryColorPalette = []string{
	"#7c3aed", "#2563eb", "#dc2626", "#0284c7", "#0d9488", "#d97706", "#4f46e5", "#65a30d", "#059669", "#db2777",
	"#1d4ed8", "#eab308", "#9333ea", "#b91c1c", "#f59e0b", "#ea580c", "#0891b2", "#be123c", "#6d28d9", "#0f766e",
	"#16a34a", "#4338ca", "#0369a1", "#e11d48", "#7e22ce", "#b45309", "#334155", "#64748b",
}

// CategoryStyle : STORES ICON AND HEX COLOR FOR A CATEGORY TOPIC
type CategoryStyle struct {
	database.BaseTable
	ID    int    `json:"id"`
	Label string `json:"label"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

func (s CategoryStyle) Fields() []database.Field {
	return database.Bind(&s,
		database.On(&s.ID),
		database.On(&s.Label).NotNull().Unique(),
		database.On(&s.Icon).NotNull(),
		database.On(&s.Color).NotNull(),
	)
}

func resolveAndValidateCategoryStyle(label, rawIcon, rawColor string) (string, string, error) {
	styles, err := database.Select[CategoryStyle]()
	if err != nil {
		return "", "", fmt.Errorf("reading category styles: %w", err)
	}
	usedIcons := make(map[string]string, len(styles))
	usedColors := make(map[string]string, len(styles))
	for _, existing := range styles {
		if strings.EqualFold(existing.Label, label) {
			continue
		}
		usedIcons[existing.Icon] = existing.Label
		usedColors[strings.ToLower(existing.Color)] = existing.Label
	}

	icon := strings.TrimSpace(rawIcon)
	if icon == "" {
		icon = firstUnusedValue(categoryIconPalette, usedIcons, defaultCategoryIcon)
	}
	if utf8.RuneCountInString(icon) > maxCategoryIconLength {
		return "", "", httperror.HTTPException{
			Status:  http.StatusBadRequest,
			Code:    "news.topicIconInvalid",
			Message: fmt.Sprintf("Icon must be at most %d characters", maxCategoryIconLength),
			Params:  map[string]any{"max": maxCategoryIconLength},
		}
	}
	if owner, taken := usedIcons[icon]; taken {
		return "", "", httperror.HTTPException{
			Status:  http.StatusConflict,
			Code:    "news.topicIconUsed",
			Message: fmt.Sprintf("Icon already used by %q", owner),
			Params:  map[string]any{"label": owner},
		}
	}

	color := strings.TrimSpace(strings.ToLower(rawColor))
	if color == "" {
		color = firstUnusedValue(categoryColorPalette, usedColors, defaultCategoryColor)
	}
	if !isValidHexColor(color) {
		return "", "", httperror.HTTPException{
			Status:  http.StatusBadRequest,
			Code:    "news.topicColorInvalid",
			Message: "Color must be a hex value like #2563eb",
		}
	}
	if owner, taken := usedColors[color]; taken {
		return "", "", httperror.HTTPException{
			Status:  http.StatusConflict,
			Code:    "news.topicColorUsed",
			Message: fmt.Sprintf("Color already used by %q", owner),
			Params:  map[string]any{"label": owner},
		}
	}
	return icon, color, nil
}

func firstUnusedValue(palette []string, used map[string]string, fallback string) string {
	for _, candidate := range palette {
		if _, exists := used[candidate]; !exists {
			return candidate
		}
	}
	return fallback
}

func isValidHexColor(value string) bool {
	if len(value) != hexColorLength || value[0] != '#' {
		return false
	}
	for i := 1; i < len(value); i++ {
		ch := value[i]
		isDigit := ch >= '0' && ch <= '9'
		isHexLower := ch >= 'a' && ch <= 'f'
		if !isDigit && !isHexLower {
			return false
		}
	}
	return true
}

func loadCategoryStyleMap() (map[string]CategoryStyle, error) {
	styles, err := database.Select[CategoryStyle]()
	if err != nil {
		return nil, fmt.Errorf("reading category styles: %w", err)
	}
	styleMap := make(map[string]CategoryStyle, len(styles))
	for _, style := range styles {
		styleMap[strings.ToLower(style.Label)] = style
	}
	return styleMap, nil
}

func upsertCategoryStyle(label, icon, color string) (CategoryStyle, error) {
	styles, err := database.Select[CategoryStyle]()
	if err != nil {
		return CategoryStyle{}, fmt.Errorf("reading category styles: %w", err)
	}
	for _, existing := range styles {
		if strings.EqualFold(existing.Label, label) {
			existing.Label = label
			existing.Icon = icon
			existing.Color = color
			if err := database.Update[CategoryStyle](existing.ID, existing); err != nil {
				return CategoryStyle{}, fmt.Errorf("updating category style %q: %w", label, err)
			}
			return existing, nil
		}
	}
	created := CategoryStyle{Label: label, Icon: icon, Color: color}
	if err := database.Insert(&created); err != nil {
		return CategoryStyle{}, fmt.Errorf("saving category style %q: %w", label, err)
	}
	return created, nil
}

func deleteCategoryStyleByLabel(label string) error {
	styles, err := database.Select[CategoryStyle]()
	if err != nil {
		return fmt.Errorf("reading category styles: %w", err)
	}
	for _, style := range styles {
		if strings.EqualFold(style.Label, label) {
			if err := database.Delete[CategoryStyle](style.ID); err != nil {
				return fmt.Errorf("deleting category style %q: %w", label, err)
			}
		}
	}
	return nil
}

func seedDefaultCategoryStyles() error {
	seeds, err := database.Select[TopicSeed](map[string]any{"name": defaultStylesSeedKey})
	if err != nil {
		return fmt.Errorf("reading category style seeds: %w", err)
	}
	if len(seeds) > 0 {
		return nil
	}
	existingTopics, err := database.Select[Topic](map[string]any{"kind": kindCategory})
	if err != nil {
		return fmt.Errorf("reading category topics: %w", err)
	}
	styleMap, err := loadCategoryStyleMap()
	if err != nil {
		return err
	}
	defaultByLabel := make(map[string]CategoryStyle, len(defaultCategoryStyles))
	for _, def := range defaultCategoryStyles {
		defaultByLabel[strings.ToLower(def.Label)] = def
	}
	for _, topic := range existingTopics {
		key := strings.ToLower(topic.Label)
		if _, hasStyle := styleMap[key]; hasStyle {
			continue
		}
		if def, ok := defaultByLabel[key]; ok {
			if _, err := upsertCategoryStyle(topic.Label, def.Icon, def.Color); err != nil {
				return err
			}
		}
	}
	seed := TopicSeed{Name: defaultStylesSeedKey}
	if err := database.Insert(&seed); err != nil {
		return fmt.Errorf("saving topic seed %q: %w", defaultStylesSeedKey, err)
	}
	return nil
}
