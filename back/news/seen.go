package news

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/SolaireFR/gosvelte/gosvelte-core/auth"
	"github.com/SolaireFR/gosvelte/gosvelte-core/database"
	"github.com/SolaireFR/gosvelte/gosvelte-core/entity"
)

// NEWS_VIEW_DATA_NAME : IDENTIFIER FOR PERSONAL DATA REGISTRATION (RGPD)
const newsViewDataName = "news_views"

// viewsMu : SERIALIZES CHECK-AND-INSERT SO CONCURRENT REQUESTS NEVER CREATE DUPLICATE VIEWS
var viewsMu sync.Mutex

// NewsView : RECORDS THAT A USER HAS DISPLAYED A NEWS ITEM
type NewsView struct {
	database.BaseTable
	ID          int       `json:"id"`
	UserSubject string    `json:"user_subject"`
	NewsID      int       `json:"news_id"`
	SeenAt      time.Time `json:"seen_at"`
}

func (v NewsView) Fields() []database.Field {
	return database.Bind(&v,
		database.On(&v.ID),
		database.On(&v.UserSubject).NotNull(),
		database.On(&v.NewsID).NotNull(),
		database.On(&v.SeenAt),
	)
}

func init() {
	entity.Register("NewsView", database.EnsureTable[NewsView])
	auth.RegisterPersonalData(auth.PersonalData{
		Name:   newsViewDataName,
		Export: exportNewsViews,
		Erase:  eraseNewsViews,
	})
}

func loadSeenNewsIDSet(userSubject string) (map[int]bool, error) {
	views, err := database.Select[NewsView](map[string]any{"usersubject": userSubject})
	if err != nil {
		return nil, fmt.Errorf("reading seen news: %w", err)
	}
	seenSet := make(map[int]bool, len(views))
	for _, view := range views {
		seenSet[view.NewsID] = true
	}
	return seenSet, nil
}

func markNewsSeenForUser(userSubject string, newsIDs []int) error {
	uniqueIDs := deduplicatePositiveIDs(newsIDs)
	if len(uniqueIDs) == 0 {
		return nil
	}
	existingNews, err := database.Select[News]()
	if err != nil {
		return fmt.Errorf("reading news: %w", err)
	}
	validNews := make(map[int]bool, len(existingNews))
	for _, item := range existingNews {
		validNews[item.ID] = true
	}

	viewsMu.Lock()
	defer viewsMu.Unlock()

	seenSet, err := loadSeenNewsIDSet(userSubject)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, newsID := range uniqueIDs {
		if !validNews[newsID] || seenSet[newsID] {
			continue
		}
		seenSet[newsID] = true
		view := NewsView{UserSubject: userSubject, NewsID: newsID, SeenAt: now}
		if err := database.Insert(&view); err != nil {
			return fmt.Errorf("saving seen news %d: %w", newsID, err)
		}
	}
	return nil
}

func deduplicatePositiveIDs(ids []int) []int {
	seen := make(map[int]bool, len(ids))
	result := make([]int, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}

func exportNewsViews(_ context.Context, user *auth.UserInfo) (any, error) {
	views, err := database.Select[NewsView](map[string]any{"usersubject": user.Subject})
	if err != nil {
		return nil, err
	}
	return views, nil
}

func eraseNewsViews(_ context.Context, user *auth.UserInfo) error {
	views, err := database.Select[NewsView](map[string]any{"usersubject": user.Subject})
	if err != nil {
		return err
	}
	for _, view := range views {
		if err := database.Delete[NewsView](view.ID); err != nil {
			return err
		}
	}
	return nil
}
