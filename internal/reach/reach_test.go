package reach_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/mokevnin/crossmatch/internal/reach"
)

func postsWithViews(now time.Time, views ...int64) []reach.Post {
	posts := make([]reach.Post, len(views))
	for i, view := range views {
		posts[i] = reach.Post{ID: int64(i + 1), PublishedAt: now.Add(-7 * 24 * time.Hour), Views: &view}
	}
	return posts
}

func assertReach(t *testing.T, posts []reach.Post, now time.Time, want int64, known bool) {
	t.Helper()
	if value, ok := reach.Calculate(posts, now); value != want || ok != known {
		t.Errorf("Calculate = (%d, %t), want (%d, %t)", value, ok, want, known)
	}
}

func TestCalculateMedian(t *testing.T) {
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name  string
		views []int64
		want  int64
		known bool
	}{
		{"empty", nil, 0, false},
		{"four posts", []int64{100, 200, 300, 400}, 0, false},
		{"five posts and a viral outlier", []int64{50000, 200, 100, 400, 300}, 300, true},
		{"even median", []int64{100, 200, 300, 400, 500, 600}, 350, true},
		{"half rounds up", []int64{100, 200, 300, 401, 500, 600}, 351, true},
		{"median does not overflow", []int64{1, 2, math.MaxInt64 - 4, math.MaxInt64 - 1, math.MaxInt64, math.MaxInt64}, math.MaxInt64 - 2, true},
		{"zero is known", []int64{0, 0, 0, 100, 200}, 0, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assertReach(t, postsWithViews(now, tt.views...), now, tt.want, tt.known)
		})
	}
}

func TestCalculateUsesLatestEligiblePosts(t *testing.T) {
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	oldest := postsWithViews(now, 0, 100)
	tied := make([]int64, 20)
	for i := range tied {
		tied[i] = int64(i+1) * 100
	}
	posts := append(oldest, postsWithViews(now, tied...)...)
	for i := range posts {
		posts[i].ID = int64(i + 1)
	}
	posts[1].PublishedAt = now.Add(-8 * 24 * time.Hour)
	posts[1].ID = 100 // An older post loses even with a higher ID.
	last := postsWithViews(now, 50000)[0]
	last.ID = 101
	last.Forwarded = true
	posts = append(posts, last)
	assertReach(t, posts, now, 1050, true)

	slices.Reverse(posts)
	original := slices.Clone(posts)
	assertReach(t, posts, now, 1050, true)
	if !slices.Equal(posts, original) {
		t.Error("Calculate changed the input order or values")
	}
	for i, post := range posts[1 : len(posts)-2] {
		if want := int64(20-i) * 100; *post.Views != want {
			t.Errorf("Calculate changed post %d views to %d, want %d", post.ID, *post.Views, want)
		}
	}
}

func TestCalculateCountsUniquePosts(t *testing.T) {
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	t.Run("duplicate IDs cannot satisfy the minimum", func(t *testing.T) {
		posts := postsWithViews(now, 100, 200, 300, 400)
		assertReach(t, append(posts, posts[0]), now, 0, false)
	})
	t.Run("highest known count for duplicate ID", func(t *testing.T) {
		posts := postsWithViews(now, 100, 200, 300, 400, 500, 900)
		posts[5].ID = posts[0].ID
		assertReach(t, posts, now, 400, true)
	})
}

func TestCalculateCountsAlbumsOnce(t *testing.T) {
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	t.Run("one album is not five posts", func(t *testing.T) {
		posts := postsWithViews(now, 100, 200, 300, 400, 500)
		for i := range posts {
			posts[i].AlbumID = 700
		}
		assertReach(t, posts, now, 0, false)
	})
	t.Run("lowest eligible message ID represents album", func(t *testing.T) {
		posts := postsWithViews(now, 100, 200, 300, 400, 900, 50)
		posts[4].AlbumID, posts[5].AlbumID = 700, 700
		assertReach(t, posts, now, 300, true)
	})
	t.Run("first eligible message with views", func(t *testing.T) {
		posts := postsWithViews(now, 100, 200, 300, 400, 900, 50, 800)
		posts[4].Views = nil
		for i := 4; i < len(posts); i++ {
			posts[i].AlbumID = 700
		}
		assertReach(t, posts, now, 200, true)
	})
}

func TestCalculateFiltersPosts(t *testing.T) {
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	const day = 24 * time.Hour
	for _, tt := range []struct {
		name   string
		change func(*reach.Post)
		known  bool
	}{
		{"too fresh", func(p *reach.Post) { p.PublishedAt = now.Add(-3*day + time.Nanosecond) }, false},
		{"exactly three days", func(p *reach.Post) { p.PublishedAt = now.Add(-3 * day) }, true},
		{"just under thirty days", func(p *reach.Post) { p.PublishedAt = now.Add(-30*day + time.Nanosecond) }, true},
		{"exactly thirty days", func(p *reach.Post) { p.PublishedAt = now.Add(-30 * day) }, false},
		{"older than thirty days", func(p *reach.Post) { p.PublishedAt = now.Add(-31 * day) }, false},
		{"forwarded", func(p *reach.Post) { p.Forwarded = true }, false},
		{"service message", func(p *reach.Post) { p.Service = true }, false},
		{"views unavailable", func(p *reach.Post) { p.Views = nil }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			posts := postsWithViews(now, 0, 100, 200, 300, 400)
			tt.change(&posts[0])
			var want int64
			if tt.known {
				want = 200
			}
			assertReach(t, posts, now, want, tt.known)
		})
	}
	t.Run("all posts ineligible", func(t *testing.T) {
		posts := postsWithViews(now, 100, 200, 300, 400, 500)
		for i := range posts {
			posts[i].Forwarded = true
		}
		assertReach(t, posts, now, 0, false)
	})
}
