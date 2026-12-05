package redis_searcher

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/BlVladimir/GolangCourse/internal/domain"
)

var ctx = context.Background()

func newTestSearcher(t *testing.T) (*MoviesSearcher, *miniredis.Miniredis, *redis.Client) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return NewMoviesSearcher(client), mr, client
}

func brokenSearcher(t *testing.T) *MoviesSearcher {
	t.Helper()
	client := redis.NewClient(&redis.Options{
		Addr:        "127.0.0.1:1",
		DialTimeout: 100 * time.Millisecond,
		MaxRetries:  0,
	})
	t.Cleanup(func() { _ = client.Close() })
	return NewMoviesSearcher(client)
}

func TestNewMoviesSearcher(t *testing.T) {
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer client.Close()

	s := NewMoviesSearcher(client)
	if s == nil {
		t.Fatal("nil searcher")
	}
	if s.client != client {
		t.Error("client not preserved")
	}
	if s.timeLive != time.Hour {
		t.Errorf("timeLive: got %v, want 1h", s.timeLive)
	}
}

func TestMoviesSearcher_IndexMovie(t *testing.T) {
	t.Run("basic: title and director indexed", func(t *testing.T) {
		s, mr, _ := newTestSearcher(t)
		if err := s.IndexMovie(ctx, domain.Movie{ID: 42, Title: "Solaris", Director: "Tarkovsky"}); err != nil {
			t.Fatal(err)
		}
		if !mr.Exists("index:solaris") {
			t.Error("index:solaris missing")
		}
		if !mr.Exists("index:tarkovsky") {
			t.Error("index:tarkovsky missing")
		}
		members, _ := mr.Members("index:solaris")
		if len(members) != 1 || members[0] != "42" {
			t.Errorf("members of index:solaris: %v", members)
		}
	})

	t.Run("lowercases words", func(t *testing.T) {
		s, mr, _ := newTestSearcher(t)
		if err := s.IndexMovie(ctx, domain.Movie{ID: 1, Title: "SOLARIS", Director: "TARKOVSKY"}); err != nil {
			t.Fatal(err)
		}
		if !mr.Exists("index:solaris") || !mr.Exists("index:tarkovsky") {
			t.Errorf("keys: %v", mr.Keys())
		}
	})

	t.Run("collapses multiple spaces", func(t *testing.T) {
		s, mr, _ := newTestSearcher(t)
		if err := s.IndexMovie(ctx, domain.Movie{ID: 1, Title: "  a   b  "}); err != nil {
			t.Fatal(err)
		}
		if !mr.Exists("index:a") || !mr.Exists("index:b") {
			t.Errorf("keys: %v", mr.Keys())
		}
	})

	t.Run("empty title and director: no keys created", func(t *testing.T) {
		s, mr, _ := newTestSearcher(t)
		if err := s.IndexMovie(ctx, domain.Movie{ID: 1}); err != nil {
			t.Fatal(err)
		}
		if keys := mr.Keys(); len(keys) != 0 {
			t.Errorf("expected no keys, got %v", keys)
		}
	})

	t.Run("idempotent: re-indexing same movie doesn't duplicate", func(t *testing.T) {
		s, mr, _ := newTestSearcher(t)
		m := domain.Movie{ID: 1, Title: "Solaris"}
		_ = s.IndexMovie(ctx, m)
		_ = s.IndexMovie(ctx, m)
		members, _ := mr.Members("index:solaris")
		if len(members) != 1 {
			t.Errorf("expected 1 member (set dedup), got %v", members)
		}
	})

	t.Run("error: broken redis", func(t *testing.T) {
		s := brokenSearcher(t)
		err := s.IndexMovie(ctx, domain.Movie{ID: 1, Title: "x"})
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestMoviesSearcher_Search(t *testing.T) {
	t.Run("empty words → nil, nil", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		ids, err := s.Search(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		if ids != nil {
			t.Errorf("expected nil, got %v", ids)
		}
	})

	t.Run("single word", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		_ = s.IndexMovie(ctx, domain.Movie{ID: 42, Title: "Solaris"})
		ids, err := s.Search(ctx, []string{"solaris"})
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) != 1 || ids[0] != 42 {
			t.Errorf("got %v", ids)
		}
	})

	t.Run("case insensitive query", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		_ = s.IndexMovie(ctx, domain.Movie{ID: 1, Title: "Solaris"})
		ids, err := s.Search(ctx, []string{"SOLARIS"})
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) != 1 || ids[0] != 1 {
			t.Errorf("got %v", ids)
		}
	})

	t.Run("AND across multiple words", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		_ = s.IndexMovie(ctx, domain.Movie{ID: 1, Title: "Solaris", Director: "Tarkovsky"})
		_ = s.IndexMovie(ctx, domain.Movie{ID: 2, Title: "Solaris"})
		_ = s.IndexMovie(ctx, domain.Movie{ID: 3, Title: "Godzilla", Director: "Tarkovsky"})

		ids, err := s.Search(ctx, []string{"solaris", "tarkovsky"})
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) != 1 || ids[0] != 1 {
			t.Errorf("want [1], got %v", ids)
		}
	})

	t.Run("one word missing → empty result", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		_ = s.IndexMovie(ctx, domain.Movie{ID: 1, Title: "Solaris"})
		ids, err := s.Search(ctx, []string{"solaris", "nonexistent"})
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) != 0 {
			t.Errorf("expected empty, got %v", ids)
		}
	})

	t.Run("no matches → empty result", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		ids, err := s.Search(ctx, []string{"nothing"})
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) != 0 {
			t.Errorf("expected empty, got %v", ids)
		}
	})

	t.Run("error: broken redis", func(t *testing.T) {
		s := brokenSearcher(t)
		_, err := s.Search(ctx, []string{"x"})
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestMoviesSearcher_Clear(t *testing.T) {
	t.Run("empty redis → nil", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		if err := s.Clear(ctx); err != nil {
			t.Fatalf("unexpected: %v", err)
		}
	})

	t.Run("deletes index and cache keys, preserves others", func(t *testing.T) {
		s, mr, _ := newTestSearcher(t)
		_ = s.IndexMovie(ctx, domain.Movie{ID: 1, Title: "Solaris"})
		_ = s.SetCached(ctx, "solaris", []domain.Movie{{ID: 1}})
		mr.Set("unrelated:key", "should survive")

		if err := s.Clear(ctx); err != nil {
			t.Fatal(err)
		}

		for _, k := range []string{"index:solaris", "cache:q=solaris"} {
			if mr.Exists(k) {
				t.Errorf("%q should be deleted", k)
			}
		}
		if !mr.Exists("unrelated:key") {
			t.Error("unrelated key must not be deleted")
		}
	})

	t.Run("error: broken redis", func(t *testing.T) {
		s := brokenSearcher(t)
		if err := s.Clear(ctx); err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestMoviesSearcher_GetCached(t *testing.T) {
	t.Run("miss → nil, false, nil", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		movies, ok, err := s.GetCached(ctx, "missing")
		if err != nil {
			t.Fatal(err)
		}
		if ok || movies != nil {
			t.Errorf("expected miss, got movies=%v ok=%v", movies, ok)
		}
	})

	t.Run("hit returns stored movies", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		orig := []domain.Movie{
			{ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"},
			{ID: 2, Title: "Godzilla"},
		}
		if err := s.SetCached(ctx, "solaris", orig); err != nil {
			t.Fatal(err)
		}

		got, ok, err := s.GetCached(ctx, "solaris")
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatal("expected cache hit")
		}
		if len(got) != 2 || got[0].ID != 1 || got[1].ID != 2 {
			t.Errorf("got %+v", got)
		}
		if got[0].Title != "Solaris" || got[0].Year != 1972 || got[0].Director != "Tarkovsky" {
			t.Errorf("base fields: %+v", got[0])
		}
	})

	t.Run("empty slice stored and read back", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		if err := s.SetCached(ctx, "empty", []domain.Movie{}); err != nil {
			t.Fatal(err)
		}
		got, ok, err := s.GetCached(ctx, "empty")
		if err != nil {
			t.Fatal(err)
		}
		if !ok || len(got) != 0 {
			t.Errorf("got %v, ok=%v", got, ok)
		}
	})

	t.Run("invalid JSON in cache", func(t *testing.T) {
		s, mr, _ := newTestSearcher(t)
		mr.Set("cache:q=bad", "not json")
		_, ok, err := s.GetCached(ctx, "bad")
		if ok {
			t.Error("ok should be false")
		}
		if err == nil {
			t.Fatal("expected unmarshal error")
		}
	})

	t.Run("error: broken redis", func(t *testing.T) {
		s := brokenSearcher(t)
		_, _, err := s.GetCached(ctx, "x")
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestMoviesSearcher_SetCached(t *testing.T) {
	t.Run("roundtrip", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		movies := []domain.Movie{{ID: 1, Title: "X"}}
		if err := s.SetCached(ctx, "q", movies); err != nil {
			t.Fatal(err)
		}
		got, ok, err := s.GetCached(ctx, "q")
		if err != nil || !ok {
			t.Fatalf("get: err=%v ok=%v", err, ok)
		}
		if len(got) != 1 || got[0].ID != 1 {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("TTL is set to 1 hour", func(t *testing.T) {
		s, _, client := newTestSearcher(t)
		if err := s.SetCached(ctx, "q", []domain.Movie{{ID: 1}}); err != nil {
			t.Fatal(err)
		}
		ttl, err := client.TTL(ctx, "cache:q=q").Result()
		if err != nil {
			t.Fatal(err)
		}
		if ttl <= 0 || ttl > time.Hour {
			t.Errorf("TTL: got %v, want in (0, 1h]", ttl)
		}
	})

	t.Run("expires after TTL", func(t *testing.T) {
		s, mr, _ := newTestSearcher(t)
		if err := s.SetCached(ctx, "q", []domain.Movie{{ID: 1}}); err != nil {
			t.Fatal(err)
		}

		// check hit
		if _, ok, _ := s.GetCached(ctx, "q"); !ok {
			t.Fatal("expected cache hit before TTL")
		}

		// fast-forward past TTL
		mr.FastForward(time.Hour + time.Second)

		if _, ok, _ := s.GetCached(ctx, "q"); ok {
			t.Error("expected cache miss after TTL")
		}
	})

	t.Run("marshal error: NaN in Ratings", func(t *testing.T) {
		s, _, _ := newTestSearcher(t)
		nan := math.NaN()
		err := s.SetCached(ctx, "x", []domain.Movie{{ID: 1, Ratings: &nan}})
		if err == nil {
			t.Fatal("expected marshal error for NaN")
		}
	})

	t.Run("error: broken redis", func(t *testing.T) {
		s := brokenSearcher(t)
		err := s.SetCached(ctx, "x", []domain.Movie{{ID: 1}})
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestMoviesSearcher_Roundtrip(t *testing.T) {
	s, _, _ := newTestSearcher(t)

	movies := []domain.Movie{
		{ID: 1, Title: "Solaris", Director: "Tarkovsky"},
		{ID: 2, Title: "Godzilla", Director: "Emmerich"},
		{ID: 3, Title: "Andrei Rublev", Director: "Tarkovsky"},
	}
	for _, m := range movies {
		if err := s.IndexMovie(ctx, m); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("by title word", func(t *testing.T) {
		ids, _ := s.Search(ctx, []string{"solaris"})
		if len(ids) != 1 || ids[0] != 1 {
			t.Errorf("want [1], got %v", ids)
		}
	})

	t.Run("by director (multiple matches)", func(t *testing.T) {
		ids, _ := s.Search(ctx, []string{"tarkovsky"})
		if len(ids) != 2 {
			t.Fatalf("want 2 ids, got %v", ids)
		}
		set := map[int]bool{ids[0]: true, ids[1]: true}
		if !set[1] || !set[3] {
			t.Errorf("want ids {1, 3}, got %v", ids)
		}
	})

	t.Run("AND across title and director", func(t *testing.T) {
		ids, _ := s.Search(ctx, []string{"solaris", "tarkovsky"})
		if len(ids) != 1 || ids[0] != 1 {
			t.Errorf("want [1], got %v", ids)
		}
	})
}
