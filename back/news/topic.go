package news

import (
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/SolaireFR/gosvelte/gosvelte-core/database"
	"github.com/SolaireFR/gosvelte/gosvelte-core/entity"
	httperror "github.com/SolaireFR/gosvelte/gosvelte-core/error"
	"github.com/SolaireFR/gosvelte/gosvelte-core/server"
)

// Types de Topic
const (
	kindTech     = "tech"     // technologie ou centre d'intérêt suivi par l'IA
	kindCategory = "category" // liste non exhaustive de catégories proposées à l'IA
	kindExclude  = "exclude"  // sujet bloqué : écarté de toutes les rubriques
)

// defaultCategoriesSeedKey : IDENTIFIES ONE-TIME DEFAULT CATEGORY SEEDING IN TopicSeed
const defaultCategoriesSeedKey = "default_categories"

// maxTopicLength : longueur maximale d'un libellé (il est recopié dans le prompt)
const maxTopicLength = 100

// Topic : une entrée de la page Configuration, envoyée à l'IA à chaque récupération
type Topic struct {
	database.BaseTable
	ID    int    `json:"id"`
	Label string `json:"label"`
	Kind  string `json:"kind"` // kindTech | kindCategory | kindExclude
}

func (t Topic) Fields() []database.Field {
	return database.Bind(&t,
		database.On(&t.ID),
		database.On(&t.Label).NotNull(),
		database.On(&t.Kind).NotNull(),
	)
}

// TopicSeed : RECORDS ONE-TIME SEEDING STEPS SO DELETED DEFAULTS ARE NOT RE-CREATED
type TopicSeed struct {
	database.BaseTable
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (s TopicSeed) Fields() []database.Field {
	return database.Bind(&s,
		database.On(&s.ID),
		database.On(&s.Name).NotNull().Unique(),
	)
}

type NewTopicDto struct {
	Label string `json:"label"`
	Kind  string `json:"kind"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

type TopicStyleDto struct {
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

type TopicInfo struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
	Kind  string `json:"kind"`
	Icon  string `json:"icon"`
	Color string `json:"color"`
}

// --- Routes (fonction …Endpoints lue par gosvelte generate) ---
func RegisterTopicEndpoints() {
	server.GET("/topics", ListTopics, memberOnly)
	server.POST("/topics", CreateTopic, memberOnly)
	server.PATCH("/topics/{id}/style", UpdateTopicStyle, memberOnly)
	server.DELETE("/topics/{id}", DeleteTopic, memberOnly)
	server.GET("/news/category-styles", ListCategoryStyles, memberOnly)
}

func init() {
	entity.Register("Topic", entity.InitFuncForEntity(RegisterTopicEndpoints, ensureTopicTables))
}

func ensureTopicTables() error {
	if err := database.EnsureTable[Topic](); err != nil {
		return err
	}
	if err := database.EnsureTable[TopicSeed](); err != nil {
		return err
	}
	if err := database.EnsureTable[CategoryStyle](); err != nil {
		return err
	}
	if err := seedDefaultCategories(); err != nil {
		return err
	}
	return seedDefaultCategoryStyles()
}

func seedDefaultCategories() error {
	seeds, err := database.Select[TopicSeed](map[string]any{"name": defaultCategoriesSeedKey})
	if err != nil {
		return fmt.Errorf("reading topic seeds: %w", err)
	}
	if len(seeds) > 0 {
		return nil
	}
	existing, err := database.Select[Topic](map[string]any{"kind": kindCategory})
	if err != nil {
		return fmt.Errorf("reading category topics: %w", err)
	}
	if len(existing) == 0 {
		for _, def := range defaultCategoryStyles {
			topic := Topic{Label: def.Label, Kind: kindCategory}
			if err := database.Insert(&topic); err != nil {
				return fmt.Errorf("seeding category %q: %w", def.Label, err)
			}
		}
	}
	seed := TopicSeed{Name: defaultCategoriesSeedKey}
	if err := database.Insert(&seed); err != nil {
		return fmt.Errorf("saving topic seed %q: %w", defaultCategoriesSeedKey, err)
	}
	return nil
}

type ListTopicsParams struct{}

type CreateTopicParams struct {
	Dto server.Body[NewTopicDto]
}

type UpdateTopicStyleParams struct {
	ID  server.IntPath
	Dto server.Body[TopicStyleDto]
}

type DeleteTopicParams struct {
	ID server.IntPath
}

type ListCategoryStylesParams struct{}

func toTopicInfo(topic Topic, styleMap map[string]CategoryStyle) TopicInfo {
	info := TopicInfo{ID: topic.ID, Label: topic.Label, Kind: topic.Kind}
	if topic.Kind != kindCategory {
		return info
	}
	if style, ok := styleMap[strings.ToLower(topic.Label)]; ok {
		info.Icon = style.Icon
		info.Color = style.Color
		return info
	}
	info.Icon = defaultCategoryIcon
	info.Color = defaultCategoryColor
	return info
}

func ListTopics(_ ListTopicsParams) ([]TopicInfo, error) {
	topics, err := database.Select[Topic]()
	if err != nil {
		return nil, fmt.Errorf("lecture de la configuration : %w", err)
	}
	styleMap, err := loadCategoryStyleMap()
	if err != nil {
		return nil, err
	}
	result := make([]TopicInfo, 0, len(topics))
	for _, topic := range topics {
		result = append(result, toTopicInfo(topic, styleMap))
	}
	return result, nil
}

func ListCategoryStyles(_ ListCategoryStylesParams) ([]CategoryStyle, error) {
	styles, err := database.Select[CategoryStyle]()
	if err != nil {
		return nil, fmt.Errorf("reading category styles: %w", err)
	}
	if styles == nil {
		return []CategoryStyle{}, nil
	}
	return styles, nil
}

// CreateTopic : libellé sans espaces superflus, requis et borné ; type tech, category ou exclude ; doublon (même type,
// casse ignorée) refusé
func CreateTopic(p CreateTopicParams) (TopicInfo, error) {
	topic := Topic{Label: strings.Join(strings.Fields(p.Dto.Value.Label), " "), Kind: p.Dto.Value.Kind}
	if topic.Kind != kindTech && topic.Kind != kindCategory && topic.Kind != kindExclude {
		return TopicInfo{}, httperror.HTTPException{Status: http.StatusBadRequest, Code: "news.topicKindInvalid", Message: "Kind must be tech, category or exclude"}
	}
	if topic.Label == "" || utf8.RuneCountInString(topic.Label) > maxTopicLength {
		return TopicInfo{}, httperror.HTTPException{Status: http.StatusBadRequest, Code: "news.topicLabelInvalid",
			Message: fmt.Sprintf("Label required (%d characters maximum)", maxTopicLength), Params: map[string]any{"max": maxTopicLength}}
	}
	var icon, color string
	if topic.Kind == kindCategory {
		var err error
		icon, color, err = resolveAndValidateCategoryStyle(topic.Label, p.Dto.Value.Icon, p.Dto.Value.Color)
		if err != nil {
			return TopicInfo{}, err
		}
	}
	existing, err := database.Select[Topic](map[string]any{"kind": topic.Kind})
	if err != nil {
		return TopicInfo{}, fmt.Errorf("lecture de la configuration : %w", err)
	}
	for _, t := range existing {
		if strings.EqualFold(t.Label, topic.Label) {
			return TopicInfo{}, httperror.HTTPException{Status: http.StatusConflict, Code: "news.topicExists",
				Message: "Already in the list", Params: map[string]any{"label": t.Label}}
		}
	}
	if err := database.Insert(&topic); err != nil {
		return TopicInfo{}, fmt.Errorf("enregistrement de « %s » : %w", topic.Label, err)
	}
	if topic.Kind == kindCategory {
		if _, err := upsertCategoryStyle(topic.Label, icon, color); err != nil {
			return TopicInfo{}, err
		}
	}
	return TopicInfo{ID: topic.ID, Label: topic.Label, Kind: topic.Kind, Icon: icon, Color: color}, nil
}

// UpdateTopicStyle : UPDATES ICON AND COLOR FOR AN EXISTING CATEGORY TOPIC
func UpdateTopicStyle(p UpdateTopicStyleParams) (TopicInfo, error) {
	found, err := database.Select[Topic](map[string]any{"id": p.ID.Value})
	if err != nil {
		return TopicInfo{}, fmt.Errorf("lecture de l'entrée %d : %w", p.ID.Value, err)
	}
	if len(found) == 0 {
		return TopicInfo{}, httperror.HTTPException{Status: http.StatusNotFound, Code: "news.topicNotFound", Message: "Entry not found"}
	}
	topic := found[0]
	if topic.Kind != kindCategory {
		return TopicInfo{}, httperror.HTTPException{Status: http.StatusBadRequest, Code: "news.topicKindInvalid", Message: "Only category topics have a style"}
	}
	icon, color, err := resolveAndValidateCategoryStyle(topic.Label, p.Dto.Value.Icon, p.Dto.Value.Color)
	if err != nil {
		return TopicInfo{}, err
	}
	style, err := upsertCategoryStyle(topic.Label, icon, color)
	if err != nil {
		return TopicInfo{}, err
	}
	return TopicInfo{ID: topic.ID, Label: topic.Label, Kind: topic.Kind, Icon: style.Icon, Color: style.Color}, nil
}

func DeleteTopic(p DeleteTopicParams) (TopicInfo, error) {
	found, err := database.Select[Topic](map[string]any{"id": p.ID.Value})
	if err != nil {
		return TopicInfo{}, fmt.Errorf("lecture de l'entrée %d : %w", p.ID.Value, err)
	}
	if len(found) == 0 {
		return TopicInfo{}, httperror.HTTPException{Status: http.StatusNotFound, Code: "news.topicNotFound", Message: "Entry not found"}
	}
	topic := found[0]
	if err := database.Delete[Topic](topic.ID); err != nil {
		return TopicInfo{}, fmt.Errorf("suppression de l'entrée %d : %w", topic.ID, err)
	}
	if topic.Kind == kindCategory {
		if err := deleteCategoryStyleByLabel(topic.Label); err != nil {
			return TopicInfo{}, err
		}
	}
	return TopicInfo{ID: topic.ID, Label: topic.Label, Kind: topic.Kind}, nil
}
