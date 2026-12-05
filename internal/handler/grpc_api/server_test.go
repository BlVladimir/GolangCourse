package grpc_api

import (
	"context"
	"errors"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	moviepb "github.com/BlVladimir/GolangCourse/api/proto"
	"github.com/BlVladimir/GolangCourse/internal/domain"
)

func startBufconnServer(t *testing.T, svc FilmService) moviepb.MovieServiceClient {
	t.Helper()

	lis := bufconn.Listen(1024 * 1024)
	srv := NewGRPCServer(svc)
	go func() {
		if err := srv.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			t.Logf("serve: %v", err)
		}
	}()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("grpc.NewClient: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	return moviepb.NewMovieServiceClient(conn)
}

func sampleMovies() []domain.Movie {
	return []domain.Movie{
		{ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"},
		{ID: 2, Title: "Godzilla", Year: 1998, Director: "Emmerich"},
	}
}

func TestServerLoadMovies(t *testing.T) {
	t.Run("success — covers pb.go Marshal/Unmarshal", func(t *testing.T) {
		svc := &fakeFilmService{
			LoadMoviesFunc: func(ctx context.Context, from, to int) ([]domain.Movie, error) {
				if from != 1 || to != 2 {
					t.Errorf("from/to: %d/%d", from, to)
				}
				return sampleMovies(), nil
			},
		}
		client := startBufconnServer(t, svc)

		resp, err := client.LoadMovies(context.Background(),
			&moviepb.LoadMoviesRequest{From: 1, To: 2})
		if err != nil {
			t.Fatalf("LoadMovies: %v", err)
		}
		if len(resp.GetMovies()) != 2 {
			t.Fatalf("len: %d", len(resp.GetMovies()))
		}
		if resp.GetMovies()[0].GetTitle() != "Solaris" {
			t.Errorf("title: %q", resp.GetMovies()[0].GetTitle())
		}
		if resp.GetMovies()[0].GetYear() != 1972 {
			t.Errorf("year: %d", resp.GetMovies()[0].GetYear())
		}
	})

	t.Run("empty result", func(t *testing.T) {
		svc := &fakeFilmService{
			LoadMoviesFunc: func(ctx context.Context, from, to int) ([]domain.Movie, error) {
				return []domain.Movie{}, nil
			},
		}
		client := startBufconnServer(t, svc)

		resp, err := client.LoadMovies(context.Background(),
			&moviepb.LoadMoviesRequest{From: 1, To: 1})
		if err != nil {
			t.Fatal(err)
		}
		if len(resp.GetMovies()) != 0 {
			t.Errorf("expected empty, got %v", resp.GetMovies())
		}
	})

	t.Run("invalid range → InvalidArgument", func(t *testing.T) {
		svc := &fakeFilmService{
			LoadMoviesFunc: func(ctx context.Context, from, to int) ([]domain.Movie, error) {
				return nil, domain.ErrInvalidRange
			},
		}
		client := startBufconnServer(t, svc)

		_, err := client.LoadMovies(context.Background(),
			&moviepb.LoadMoviesRequest{From: 3, To: 1})
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.InvalidArgument {
			t.Errorf("want InvalidArgument, got %v", err)
		}
	})

	t.Run("upstream → Unavailable", func(t *testing.T) {
		svc := &fakeFilmService{
			LoadMoviesFunc: func(ctx context.Context, from, to int) ([]domain.Movie, error) {
				return nil, domain.ErrUpstream
			},
		}
		client := startBufconnServer(t, svc)

		_, err := client.LoadMovies(context.Background(),
			&moviepb.LoadMoviesRequest{From: 1, To: 1})
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.Unavailable {
			t.Errorf("want Unavailable, got %v", err)
		}
	})

	t.Run("panic → Internal (recovery interceptor)", func(t *testing.T) {
		svc := &fakeFilmService{
			LoadMoviesFunc: func(ctx context.Context, from, to int) ([]domain.Movie, error) {
				panic("boom")
			},
		}
		client := startBufconnServer(t, svc)

		_, err := client.LoadMovies(context.Background(),
			&moviepb.LoadMoviesRequest{From: 1, To: 1})
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.Internal {
			t.Errorf("want Internal, got %v", err)
		}
	})
}

func TestServerGetLastMovie(t *testing.T) {
	t.Run("success — covers Movie Marshal", func(t *testing.T) {
		svc := &fakeFilmService{
			GetLastMovieFunc: func(ctx context.Context) (domain.Movie, error) {
				return domain.Movie{ID: 42, Title: "Solaris", Year: 1972, Director: "Tarkovsky"}, nil
			},
		}
		client := startBufconnServer(t, svc)

		movie, err := client.GetLastMovie(context.Background(), &moviepb.GetLastMovieRequest{})
		if err != nil {
			t.Fatal(err)
		}
		if movie.GetId() != 42 || movie.GetTitle() != "Solaris" {
			t.Errorf("got %+v", movie)
		}
	})

	t.Run("not found → NotFound", func(t *testing.T) {
		svc := &fakeFilmService{
			GetLastMovieFunc: func(ctx context.Context) (domain.Movie, error) {
				return domain.Movie{}, domain.ErrNotFound
			},
		}
		client := startBufconnServer(t, svc)

		_, err := client.GetLastMovie(context.Background(), &moviepb.GetLastMovieRequest{})
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.NotFound {
			t.Errorf("want NotFound, got %v", err)
		}
	})

	t.Run("generic error → Internal", func(t *testing.T) {
		svc := &fakeFilmService{
			GetLastMovieFunc: func(ctx context.Context) (domain.Movie, error) {
				return domain.Movie{}, errors.New("db down")
			},
		}
		client := startBufconnServer(t, svc)

		_, err := client.GetLastMovie(context.Background(), &moviepb.GetLastMovieRequest{})
		st, ok := status.FromError(err)
		if !ok || st.Code() != codes.Internal {
			t.Errorf("want Internal, got %v", err)
		}
	})
}
