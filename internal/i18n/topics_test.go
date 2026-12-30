package i18n

import (
	"strings"
	"testing"
)

func TestTopicGroups(t *testing.T) {
	groups := TopicGroups()
	if len(groups) != 8 {
		t.Errorf("got %d groups, want 8", len(groups))
	}
	seen := make(map[string]bool)
	check := func(id ID, prefix string) {
		t.Helper()
		key := id.Key()
		if !strings.HasPrefix(key, prefix) {
			t.Errorf("expected a %q key, got %q", prefix, key)
		}
		if seen[key] {
			t.Errorf("duplicate catalog entry %q", key)
		}
		seen[key] = true
	}
	count := 0
	for _, group := range groups {
		check(group.Name, "topic_group.")
		if len(group.Topics) == 0 {
			t.Errorf("empty group %q", group.Name.Key())
		}
		for _, topic := range group.Topics {
			check(topic, "topic.")
			count++
		}
	}
	if count != 34 {
		t.Errorf("got %d topics, want 34", count)
	}
	for key := range loadCatalog(t, supported[0]) {
		if (strings.HasPrefix(key, "topic.") || strings.HasPrefix(key, "topic_group.")) && !seen[key] {
			t.Errorf("%q is missing from TopicGroups", key)
		}
	}
}
