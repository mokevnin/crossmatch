// Package reach estimates a channel's typical post views from recent publications.
package reach

import (
	"cmp"
	"slices"
	"time"
)

const (
	minPosts = 5
	maxPosts = 20
	minAge   = 3 * 24 * time.Hour
	maxAge   = 30 * 24 * time.Hour
)

// Post describes one message in the channel being measured. Repeated snapshots
// of the same ID must agree on publication time and album membership.
type Post struct {
	ID          int64
	PublishedAt time.Time
	Views       *int64 // A nonnegative count, or nil when unavailable.
	AlbumID     int64  // Zero means the post is not part of an album.
	Forwarded   bool
	Service     bool
}

// Calculate returns the rounded median views among the latest 20 qualifying
// publications aged at least 3 and less than 30 days. With fewer than five,
// it returns false; a known median may be zero. It does not modify posts.
func Calculate(posts []Post, now time.Time) (value int64, known bool) {
	qualified := publications(posts, now)
	if len(qualified) < minPosts {
		return 0, false
	}
	if len(qualified) > maxPosts {
		slices.SortFunc(qualified, func(a, b Post) int {
			if order := b.PublishedAt.Compare(a.PublishedAt); order != 0 {
				return order
			}
			return cmp.Compare(b.ID, a.ID)
		})
		qualified = qualified[:maxPosts]
	}
	views := make([]int64, len(qualified))
	for i, post := range qualified {
		views[i] = *post.Views
	}
	slices.Sort(views)
	middle := len(views) / 2
	high := views[middle]
	if len(views)%2 != 0 {
		return high, true
	}
	// Subtract half the gap to round up without overflowing a sum of counts.
	return high - (high-views[middle-1])/2, true
}

func publications(posts []Post, now time.Time) []Post {
	byID := make(map[int64]Post)
	for _, post := range posts {
		age := now.Sub(post.PublishedAt)
		if age < minAge || age >= maxAge || post.Forwarded || post.Service || post.Views == nil {
			continue
		}
		if current, exists := byID[post.ID]; !exists || *post.Views > *current.Views {
			byID[post.ID] = post
		}
	}

	qualified := make([]Post, 0, len(byID))
	byAlbum := make(map[int64]Post)
	for _, post := range byID {
		if post.AlbumID == 0 {
			qualified = append(qualified, post)
			continue
		}
		if current, exists := byAlbum[post.AlbumID]; !exists || post.ID < current.ID {
			byAlbum[post.AlbumID] = post
		}
	}
	for _, post := range byAlbum {
		qualified = append(qualified, post)
	}
	return qualified
}
