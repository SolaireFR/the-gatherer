// Package news : veille quotidienne. Chaque jour à minuit, un seul prompt demande à Mistral (avec recherche web) les news
// de la veille : générales, informatique et technologie, alternatives récentes aux technologies suivies. Les news sont
// enregistrées, consultables jour par jour et marquables en favori.
package news

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/SolaireFR/gosvelte/gosvelte-core/auth"
	"github.com/SolaireFR/gosvelte/gosvelte-core/database"
	"github.com/SolaireFR/gosvelte/gosvelte-core/entity"
	httperror "github.com/SolaireFR/gosvelte/gosvelte-core/error"
	"github.com/SolaireFR/gosvelte/gosvelte-core/server"
)

// isoDay : format des jours (News.Day, FetchRun.Day, paramètre ?day=)
const isoDay = "2006-01-02"

// memberOnly : routes réservées au rôle basic-user (admin passe partout) ; nouveau compte = aucun rôle, à attribuer dans /admin/users
var memberOnly = auth.Require("basic-user")

// News : une actualité renvoyée par l'IA
type News struct {
	database.BaseTable
	ID          int    `json:"id"`
	Day         string `json:"day"`     // jour de l'actualité (AAAA-MM-JJ) : la veille de la récupération
	Section     string `json:"section"` // rubrique : clé de newsSections
	Title       string `json:"title"`
	Description string `json:"description"`
	Link        string `json:"link"`
	Source      string `json:"source"`
	// Categories : choisies par l'IA, séparées par des virgules (la base ne stocke pas de liste)
	Categories string    `json:"categories"`
	Favorite   bool      `json:"favorite"`
	CreatedAt  time.Time `json:"created_at"`
}

func (n News) Fields() []database.Field {
	return database.Bind(&n,
		database.On(&n.ID),
		database.On(&n.Day).NotNull(),
		database.On(&n.Section).NotNull(),
		database.On(&n.Title).NotNull(),
		database.On(&n.Description).Text(),
		database.On(&n.Link).NotNull().Unique(),
		database.On(&n.Source),
		database.On(&n.Categories),
		database.On(&n.Favorite),
		database.On(&n.CreatedAt),
	)
}

// --- Routes (fonction …Endpoints lue par gosvelte generate) ---
func RegisterNewsEndpoints() {
	server.GET("/news/days", ListNewsDays, memberOnly)
	server.GET("/news/favorites", ListFavoriteNews, memberOnly)
	server.GET("/news", ListNews, memberOnly)
	server.POST("/news/seen", MarkNewsSeen, memberOnly)
	server.POST("/news/{id}/favorite", ToggleFavorite, memberOnly)
}

func init() {
	entity.Register("News", entity.InitFuncForEntity(RegisterNewsEndpoints, database.EnsureTable[News]))
}

type NewsDay struct {
	Day       string `json:"day"`
	HasUnseen bool   `json:"has_unseen"`
}

type DayNews struct {
	Items     []News `json:"items"`
	UnseenIDs []int  `json:"unseen_ids"`
}

type MarkNewsSeenDto struct {
	NewsIDs []int `json:"news_ids"`
}

type ListNewsDaysParams struct {
	User server.User
}

type ListNewsParams struct {
	Day  server.Query
	User server.User
}

type MarkNewsSeenParams struct {
	Dto  server.Body[MarkNewsSeenDto]
	User server.User
}

type ListFavoriteNewsParams struct{}

type ToggleFavoriteParams struct {
	ID server.IntPath
}

func userSubjectFromParam(userParam server.User) (string, error) {
	user, ok := userParam.Value.(*auth.UserInfo)
	if !ok || user == nil || user.Subject == "" {
		return "", httperror.HTTPException{Status: http.StatusUnauthorized, Code: "auth.required", Message: "Authentication required"}
	}
	return user.Subject, nil
}

func listNewsDaysForUser(userSubject string) ([]NewsDay, error) {
	all, err := database.Select[News]()
	if err != nil {
		return nil, fmt.Errorf("lecture des news : %w", err)
	}
	seenSet, err := loadSeenNewsIDSet(userSubject)
	if err != nil {
		return nil, err
	}
	dayHasUnseen := make(map[string]bool)
	for _, n := range all {
		if _, exists := dayHasUnseen[n.Day]; !exists {
			dayHasUnseen[n.Day] = false
		}
		if !seenSet[n.ID] {
			dayHasUnseen[n.Day] = true
		}
	}
	days := make([]NewsDay, 0, len(dayHasUnseen))
	for day, hasUnseen := range dayHasUnseen {
		days = append(days, NewsDay{Day: day, HasUnseen: hasUnseen})
	}
	slices.SortFunc(days, func(a, b NewsDay) int { return cmp.Compare(b.Day, a.Day) })
	return days, nil
}

// ListNewsDays : jours qui ont des news, du plus récent au plus ancien (navigation jour par jour du front)
func ListNewsDays(p ListNewsDaysParams) ([]NewsDay, error) {
	userSubject, err := userSubjectFromParam(p.User)
	if err != nil {
		return nil, err
	}
	return listNewsDaysForUser(userSubject)
}

func normalizeSection(section string) string {
	if section == "tech" {
		return "tech"
	}
	return "generales"
}

// ListNews : news d'un jour, rangées par rubrique (ordre de newsSections) puis dans l'ordre donné par l'IA
func ListNews(p ListNewsParams) (DayNews, error) {
	if _, err := time.Parse(isoDay, p.Day.Value); err != nil {
		return DayNews{}, httperror.HTTPException{Status: http.StatusBadRequest, Code: "news.dayInvalid", Message: "Day expected as YYYY-MM-DD"}
	}
	userSubject, err := userSubjectFromParam(p.User)
	if err != nil {
		return DayNews{}, err
	}
	items, err := database.Select[News](map[string]any{"day": p.Day.Value})
	if err != nil {
		return DayNews{}, fmt.Errorf("lecture des news du %s : %w", p.Day.Value, err)
	}
	for i := range items {
		items[i].Section = normalizeSection(items[i].Section)
	}
	slices.SortStableFunc(items, func(a, b News) int { return cmp.Compare(sectionRank(a.Section), sectionRank(b.Section)) })
	seenSet, err := loadSeenNewsIDSet(userSubject)
	if err != nil {
		return DayNews{}, err
	}
	unseenIDs := make([]int, 0)
	for _, item := range items {
		if !seenSet[item.ID] {
			unseenIDs = append(unseenIDs, item.ID)
		}
	}
	if items == nil {
		items = []News{}
	}
	return DayNews{Items: items, UnseenIDs: unseenIDs}, nil
}

// MarkNewsSeen : RECORDS DISPLAYED NEWS AS SEEN FOR THE CURRENT USER AND RETURNS UPDATED DAYS
func MarkNewsSeen(p MarkNewsSeenParams) ([]NewsDay, error) {
	userSubject, err := userSubjectFromParam(p.User)
	if err != nil {
		return nil, err
	}
	if err := markNewsSeenForUser(userSubject, p.Dto.Value.NewsIDs); err != nil {
		return nil, err
	}
	return listNewsDaysForUser(userSubject)
}

// ListFavoriteNews : toutes les news en favori, les plus récentes d'abord
func ListFavoriteNews(_ ListFavoriteNewsParams) ([]News, error) {
	items, err := database.Select[News](map[string]any{"favorite": true})
	if err != nil {
		return nil, fmt.Errorf("lecture des favoris : %w", err)
	}
	slices.SortStableFunc(items, func(a, b News) int { return cmp.Compare(b.Day, a.Day) })
	return items, nil
}

// ToggleFavorite : ajoute la news aux favoris, ou l'en retire ; renvoie la news à jour
func ToggleFavorite(p ToggleFavoriteParams) (News, error) {
	found, err := database.Select[News](map[string]any{"id": p.ID.Value})
	if err != nil {
		return News{}, fmt.Errorf("lecture de la news %d : %w", p.ID.Value, err)
	}
	if len(found) == 0 {
		return News{}, httperror.HTTPException{Status: http.StatusNotFound, Code: "news.notFound", Message: "News not found"}
	}
	item := found[0]
	item.Favorite = !item.Favorite
	if err := database.Update[News](item.ID, item); err != nil {
		return News{}, fmt.Errorf("mise à jour du favori %d : %w", item.ID, err)
	}
	return item, nil
}
