package news

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/SolaireFR/gosvelte/gosvelte-core/auth"
	"github.com/SolaireFR/gosvelte/gosvelte-core/database"
	_ "github.com/SolaireFR/gosvelte/gosvelte-core/database/sqlite"
	"github.com/SolaireFR/gosvelte/gosvelte-core/server"
)

func TestMain(m *testing.M) {
	if os.Getenv("GOSVELTE_TEST_CHILD") == "1" {
		os.Exit(m.Run())
	}
	dir, err := os.MkdirTemp("", "news-seen-test-*")
	if err != nil {
		panic(err)
	}
	cmd := exec.Command(os.Args[0], os.Args[1:]...)
	cmd.Env = append(os.Environ(), "GOSVELTE_TEST_CHILD=1", "DB_NAME=news_seen_test", "SQLITE_PATH="+dir)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err = cmd.Run()
	os.RemoveAll(dir)
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		os.Exit(exitErr.ExitCode())
	}
	if err != nil {
		panic(err)
	}
	os.Exit(0)
}

func setupSeenTestDB(t *testing.T) {
	t.Helper()
	if err := database.ResetConnection(); err != nil {
		t.Fatalf("database.ResetConnection failed: %v", err)
	}
	t.Cleanup(func() {
		database.CloseConnection()
	})
	if err := database.EnsureTable[News](); err != nil {
		t.Fatalf("EnsureTable[News] failed: %v", err)
	}
	if err := database.EnsureTable[NewsView](); err != nil {
		t.Fatalf("EnsureTable[NewsView] failed: %v", err)
	}
}

func insertTestNews(t *testing.T, day, section, title, link string) News {
	t.Helper()
	item := News{
		Day:       day,
		Section:   section,
		Title:     title,
		Link:      link,
		Source:    "example.com",
		CreatedAt: time.Now(),
	}
	if err := database.Insert(&item); err != nil {
		t.Fatalf("Insert news failed: %v", err)
	}
	return item
}

func TestNewsSeenFlowAndPerUserIsolation(t *testing.T) {
	setupSeenTestDB(t)

	n1 := insertTestNews(t, "2026-12-13", "alternatives", "News 1", "https://example.com/1")
	n2 := insertTestNews(t, "2026-12-13", "tech", "News 2", "https://example.com/2")
	n3 := insertTestNews(t, "2026-12-12", "tech", "News 3", "https://example.com/3")

	userA := &auth.UserInfo{ID: 1, Username: "alice", Subject: "sub-alice"}
	userB := &auth.UserInfo{ID: 2, Username: "bob", Subject: "sub-bob"}

	daysA, err := ListNewsDays(ListNewsDaysParams{User: server.User{Value: userA}})
	if err != nil {
		t.Fatalf("ListNewsDays failed: %v", err)
	}
	if len(daysA) != 2 || !daysA[0].HasUnseen || !daysA[1].HasUnseen {
		t.Fatalf("unexpected initial days for alice: %+v", daysA)
	}

	dayNewsA, err := ListNews(ListNewsParams{Day: server.Query{Value: "2026-12-13"}, User: server.User{Value: userA}})
	if err != nil {
		t.Fatalf("ListNews failed: %v", err)
	}
	if len(dayNewsA.Items) != 2 || len(dayNewsA.UnseenIDs) != 2 {
		t.Fatalf("expected 2 items and 2 unseen IDs, got %d items, %v unseen", len(dayNewsA.Items), dayNewsA.UnseenIDs)
	}
	if dayNewsA.Items[0].Section != "generales" || dayNewsA.Items[1].Section != "tech" {
		t.Fatalf("expected non-tech section normalized to generales and ordered first, got %s then %s", dayNewsA.Items[0].Section, dayNewsA.Items[1].Section)
	}

	// MARK ONLY ONE NEWS OF 2026-12-13 AS SEEN (SIMULATING SECTION FILTER)
	updatedDays, err := MarkNewsSeen(MarkNewsSeenParams{
		Dto:  server.Body[MarkNewsSeenDto]{Value: MarkNewsSeenDto{NewsIDs: []int{n1.ID, n1.ID, 99999, -1}}},
		User: server.User{Value: userA},
	})
	if err != nil {
		t.Fatalf("MarkNewsSeen partial failed: %v", err)
	}
	if !updatedDays[0].HasUnseen || updatedDays[0].Day != "2026-12-13" {
		t.Fatalf("expected 2026-12-13 to still have unseen news, got %+v", updatedDays)
	}

	dayNewsA, err = ListNews(ListNewsParams{Day: server.Query{Value: "2026-12-13"}, User: server.User{Value: userA}})
	if err != nil {
		t.Fatalf("ListNews after partial mark failed: %v", err)
	}
	if len(dayNewsA.UnseenIDs) != 1 || dayNewsA.UnseenIDs[0] != n2.ID {
		t.Fatalf("expected only news %d unseen, got %v", n2.ID, dayNewsA.UnseenIDs)
	}

	// MARK REMAINING NEWS OF 2026-12-13 AS SEEN
	updatedDays, err = MarkNewsSeen(MarkNewsSeenParams{
		Dto:  server.Body[MarkNewsSeenDto]{Value: MarkNewsSeenDto{NewsIDs: []int{n2.ID}}},
		User: server.User{Value: userA},
	})
	if err != nil {
		t.Fatalf("MarkNewsSeen full failed: %v", err)
	}
	if updatedDays[0].HasUnseen || !updatedDays[1].HasUnseen {
		t.Fatalf("expected 2026-12-13 seen and 2026-12-12 unseen, got %+v", updatedDays)
	}

	// USER B STILL HAS ALL DAYS AND NEWS UNSEEN
	daysB, err := ListNewsDays(ListNewsDaysParams{User: server.User{Value: userB}})
	if err != nil {
		t.Fatalf("ListNewsDays for bob failed: %v", err)
	}
	if len(daysB) != 2 || !daysB[0].HasUnseen || !daysB[1].HasUnseen {
		t.Fatalf("expected all days unseen for bob, got %+v", daysB)
	}

	// MARK ONE FOR USER B AND VERIFY RGPD EXPORT & ERASE ONLY AFFECTS USER A
	if _, err := MarkNewsSeen(MarkNewsSeenParams{
		Dto:  server.Body[MarkNewsSeenDto]{Value: MarkNewsSeenDto{NewsIDs: []int{n3.ID}}},
		User: server.User{Value: userB},
	}); err != nil {
		t.Fatalf("MarkNewsSeen for bob failed: %v", err)
	}

	exported, err := exportNewsViews(context.Background(), userA)
	if err != nil {
		t.Fatalf("exportNewsViews failed: %v", err)
	}
	exportedViews, ok := exported.([]NewsView)
	if !ok || len(exportedViews) != 2 {
		t.Fatalf("expected 2 exported views for alice, got %T (%+v)", exported, exported)
	}

	if err := eraseNewsViews(context.Background(), userA); err != nil {
		t.Fatalf("eraseNewsViews failed: %v", err)
	}
	remainingB, err := loadSeenNewsIDSet(userB.Subject)
	if err != nil {
		t.Fatalf("loadSeenNewsIDSet for bob failed: %v", err)
	}
	if !remainingB[n3.ID] || len(remainingB) != 1 {
		t.Fatalf("expected bob's views to remain intact, got %+v", remainingB)
	}
}

func TestCategoryTopicsSeedingAndLoad(t *testing.T) {
	setupSeenTestDB(t)
	if err := ensureTopicTables(); err != nil {
		t.Fatalf("ensureTopicTables failed: %v", err)
	}

	techs, excludes, categories, err := loadTopics()
	if err != nil {
		t.Fatalf("loadTopics failed: %v", err)
	}
	if len(techs) != 0 || len(excludes) != 0 || len(categories) != len(defaultCategoryStyles) {
		t.Fatalf("unexpected initial topics: techs=%v excludes=%v categories=%v", techs, excludes, categories)
	}

	styles, err := ListCategoryStyles(ListCategoryStylesParams{})
	if err != nil || len(styles) != len(defaultCategoryStyles) {
		t.Fatalf("expected %d seeded styles, got %d (err=%v)", len(defaultCategoryStyles), len(styles), err)
	}

	// DELETE ALL SEEDED CATEGORIES AND VERIFY THEY ARE NOT RE-SEEDED ON NEXT STARTUP
	allTopics, err := ListTopics(ListTopicsParams{})
	if err != nil {
		t.Fatalf("ListTopics failed: %v", err)
	}
	for _, topic := range allTopics {
		if _, err := DeleteTopic(DeleteTopicParams{ID: server.IntPath{Value: topic.ID}}); err != nil {
			t.Fatalf("DeleteTopic failed: %v", err)
		}
	}
	if err := ensureTopicTables(); err != nil {
		t.Fatalf("second ensureTopicTables failed: %v", err)
	}
	_, _, categories, err = loadTopics()
	if err != nil || len(categories) != 0 {
		t.Fatalf("expected deleted default categories not to re-seed, got %v (err=%v)", categories, err)
	}

	created, err := CreateTopic(CreateTopicParams{Dto: server.Body[NewTopicDto]{
		Value: NewTopicDto{Label: "Rust", Kind: kindCategory, Icon: "code", Color: "#ea580c"},
	}})
	if err != nil || created.Kind != kindCategory || created.Label != "Rust" || created.Icon != "code" || created.Color != "#ea580c" {
		t.Fatalf("CreateTopic category failed: %+v (err=%v)", created, err)
	}

	updated, err := UpdateTopicStyle(UpdateTopicStyleParams{
		ID:  server.IntPath{Value: created.ID},
		Dto: server.Body[TopicStyleDto]{Value: TopicStyleDto{Icon: "zap", Color: "#2563eb"}},
	})
	if err != nil || updated.Icon != "zap" || updated.Color != "#2563eb" {
		t.Fatalf("UpdateTopicStyle failed: %+v (err=%v)", updated, err)
	}

	if _, err := UpdateTopicStyle(UpdateTopicStyleParams{
		ID:  server.IntPath{Value: created.ID},
		Dto: server.Body[TopicStyleDto]{Value: TopicStyleDto{Icon: "zap", Color: "not-a-color"}},
	}); err == nil {
		t.Fatal("expected invalid color to be rejected")
	}

	// CREATE SECOND CATEGORY WITH EMPTY STYLE -> AUTO-ASSIGNS UNUSED ICON AND COLOR
	second, err := CreateTopic(CreateTopicParams{Dto: server.Body[NewTopicDto]{
		Value: NewTopicDto{Label: "Go", Kind: kindCategory},
	}})
	if err != nil {
		t.Fatalf("CreateTopic auto-style failed: %v", err)
	}
	if second.Icon == "" || second.Color == "" || second.Icon == updated.Icon || second.Color == updated.Color {
		t.Fatalf("expected distinct auto-assigned icon/color, got %+v vs %+v", second, updated)
	}

	// DUPLICATE ICON OR COLOR MUST BE REJECTED
	if _, err := CreateTopic(CreateTopicParams{Dto: server.Body[NewTopicDto]{
		Value: NewTopicDto{Label: "Zig", Kind: kindCategory, Icon: updated.Icon, Color: "#16a34a"},
	}}); err == nil {
		t.Fatal("expected duplicate icon to be rejected")
	}
	if _, err := CreateTopic(CreateTopicParams{Dto: server.Body[NewTopicDto]{
		Value: NewTopicDto{Label: "Zig", Kind: kindCategory, Icon: "book", Color: updated.Color},
	}}); err == nil {
		t.Fatal("expected duplicate color to be rejected")
	}
}
