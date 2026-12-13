package grpctransport

import (
	pb "VKOpenPlayer/gen/track/v1"
	DTO "VKOpenPlayer/service/musicService/DTO"
	"context"
	"crypto/rsa"
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Service interface {
	GetTrack(ctx context.Context, request DTO.GetTrackRequest) (DTO.GetTrackResponse, error)
	GetListArtistTracks(ctx context.Context, request DTO.GetListArtistTracksRequest) (DTO.GetListArtistTracksResponse, error)
	DeleteFollowTrackByUser(ctx context.Context, request DTO.DeleteFollowTrackByUserRequest) error
	PutFollowTrackByUser(ctx context.Context, request DTO.PutFollowTrackByUserRequest) error
	GetFollowTracksByUser(ctx context.Context, request DTO.GetFollowTracksByUserRequest) (DTO.GetFollowTracksByUserResponse, error)
	Search(ctx context.Context, query string) (DTO.SearchResponse, error)
}

type MusicService struct {
	service Service
	pb.UnimplementedMusicServiceServer
}

func NewServer(service Service) *MusicService {
	return &MusicService{service: service}
}

type UserIdKey struct {
}

func MusicServiceJWTToken(key *rsa.PublicKey) grpc.UnaryServerInterceptor {
	parser := jwt.NewParser(
		jwt.WithAudience("VKOpenPlayer"),
		jwt.WithIssuer("Auth"),
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithExpirationRequired(),
	)
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler) (any, error) {

		switch info.FullMethod {
		case pb.MusicService_GetFollowTracksByUser_FullMethodName,
			pb.MusicService_PutFollowTrackByUser_FullMethodName,
			pb.MusicService_DeleteFollowTrackByUser_FullMethodName:
			// Для этих методов нужен JWT.
		default:
			return handler(ctx, req)
		}
		val := metadata.ValueFromIncomingContext(ctx, "authorization")
		if len(val) != 1 {
			return nil, status.Error(codes.Unauthenticated, "Bearer token required")
		}
		parts := strings.Fields(val[0])

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return nil, status.Error(codes.Unauthenticated, "Bearer token required")
		}

		claims := &jwt.RegisteredClaims{}
		token, err := parser.ParseWithClaims(parts[1], claims, func(_ *jwt.Token) (any, error) { return key, nil })
		if err != nil || !token.Valid || claims.Subject == "" {
			return nil, status.Error(codes.Unauthenticated, "invalid access token")
		}
		return handler(context.WithValue(ctx, UserIdKey{}, claims.Subject), req)
	}

}
func (m *MusicService) Search(ctx context.Context, request *pb.SearchRequest) (*pb.SearchResponse, error) {
	query := request.GetQuery()
	if query == "" {
		return nil, status.Error(codes.InvalidArgument, "error input search")
	}
	res, err := m.service.Search(ctx, request.GetQuery())

	if err != nil {
		log.Printf("search failed: %v", err)
		return nil, status.Error(codes.Internal, "не удалось выполнить поиск")
	}
	if res.Result == nil {
		return &pb.SearchResponse{}, nil
	}

	items := make([]*pb.SearchResponseItem, 0, len(*res.Result))
	for _, item := range *res.Result {
		items = append(items, &pb.SearchResponseItem{
			Id:    item.ID,
			Kind:  item.Kind,
			Title: item.Title,
		})
	}

	return &pb.SearchResponse{Items: items}, nil
}
func (m *MusicService) PutFollowTrackByUser(ctx context.Context, request *pb.PutTrackByUserRequest) (*emptypb.Empty, error) {
	var UserIDString string = ctx.Value(UserIdKey{}).(string)
	UserID, err := strconv.ParseInt(UserIDString, 10, 64)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "Invalid id user")
	}
	TrackID, err := strconv.ParseInt(request.GetTrackId(), 10, 64)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Track id should be int64")
	}
	err = m.service.PutFollowTrackByUser(ctx, DTO.PutFollowTrackByUserRequest{UserID: UserID, TrackID: TrackID})
	return &emptypb.Empty{}, err
}
func (m *MusicService) GetFollowTracksByUser(ctx context.Context, request *pb.GetFollowTracksByUserRequest) (*pb.GetFollowTracksByUserResponse, error) {
	var UserIDString string = ctx.Value(UserIdKey{}).(string)
	UserID, err := strconv.ParseInt(UserIDString, 10, 64)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "Invalid id user")
	}
	result, err := m.service.GetFollowTracksByUser(ctx, DTO.GetFollowTracksByUserRequest{UserID: UserID})
	if err != nil {
		return nil, err
	}
	tracks := make([]*pb.Track, 0, len(*result.Tracks))
	for _, source := range *result.Tracks {
		track := pb.Track{
			Id:           source.ID,
			Title:        source.Title,
			DurationMs:   source.DurationMs,
			Artists:      make([]*pb.Artist, 0, len(source.Artists)),
			Photos:       make([]*pb.TrackPhoto, 0, len(source.Photos)),
			AudioStreams: make([]*pb.PlaybackSource, 0, len(source.AudioStreams)),
		}

		for _, artist := range source.Artists {
			track.Artists = append(track.Artists, &pb.Artist{
				Id:   artist.ID,
				Name: artist.Name,
			})
		}

		for _, photo := range source.Photos {
			track.Photos = append(track.Photos, &pb.TrackPhoto{
				Name: photo.Name,
				Url:  photo.URL,
			})
		}

		for _, stream := range source.AudioStreams {
			track.AudioStreams = append(track.AudioStreams, &pb.PlaybackSource{
				Protocol: playbackProtocol(stream.Type),
				Url:      stream.URL,
				MimeType: "audio/mpeg",
			})
		}
		tracks = append(tracks, &track)
	}
	return &pb.GetFollowTracksByUserResponse{Tracks: tracks}, nil
}

func (m *MusicService) DeleteFollowTrackByUser(ctx context.Context, request *pb.DeleteTrackByUserRequest) (*emptypb.Empty, error) {
	var UserIDString string = ctx.Value(UserIdKey{}).(string)
	UserID, err := strconv.ParseInt(UserIDString, 10, 64)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "Invalid id user")
	}
	TrackID, err := strconv.ParseInt(request.GetTrackId(), 10, 64)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "Track id should be int64")
	}
	err = m.service.DeleteFollowTrackByUser(ctx, DTO.DeleteFollowTrackByUserRequest{
		TrackID: TrackID,
		UserID:  UserID,
	})
	return &emptypb.Empty{}, nil

}

func playbackProtocol(sourceType string) pb.PlaybackProtocol {
	switch sourceType {
	case "mp3", "aac", "aac_low", "flac":
		return pb.PlaybackProtocol_PLAYBACK_PROTOCOL_DIRECT

	case "hls_range", "hls_ts":
		return pb.PlaybackProtocol_PLAYBACK_PROTOCOL_HLS

	case "dash":
		return pb.PlaybackProtocol_PLAYBACK_PROTOCOL_DASH

	default:
		return pb.PlaybackProtocol_PLAYBACK_PROTOCOL_UNSPECIFIED
	}
}
func (m *MusicService) GetListArtistTracks(ctx context.Context, request *pb.GetListArtistTracksRequest) (*pb.GetListArtistTracksResponse, error) {
	artistID, err := strconv.ParseInt(request.GetArtistId(), 10, 64)
	if err != nil || artistID <= 0 {
		return nil, status.Error(codes.InvalidArgument, "artist_id must be a positive int64")
	}

	result, err := m.service.GetListArtistTracks(
		ctx,
		DTO.GetListArtistTracksRequest{ArtistID: artistID})
	if err != nil {
		return nil, fmt.Errorf("get artist tracks: %w", err)
	}
	tracks := make([]*pb.Track, 0, len(*result.Tracks))
	for _, source := range *result.Tracks {
		track := pb.Track{
			Id:           source.ID,
			Title:        source.Title,
			DurationMs:   source.DurationMs,
			Artists:      make([]*pb.Artist, 0, len(source.Artists)),
			Photos:       make([]*pb.TrackPhoto, 0, len(source.Photos)),
			AudioStreams: make([]*pb.PlaybackSource, 0, len(source.AudioStreams)),
		}

		for _, artist := range source.Artists {
			track.Artists = append(track.Artists, &pb.Artist{
				Id:   artist.ID,
				Name: artist.Name,
			})
		}

		for _, photo := range source.Photos {
			track.Photos = append(track.Photos, &pb.TrackPhoto{
				Name: photo.Name,
				Url:  photo.URL,
			})
		}

		for _, stream := range source.AudioStreams {
			track.AudioStreams = append(track.AudioStreams, &pb.PlaybackSource{
				Protocol: playbackProtocol(stream.Type),
				Url:      stream.URL,
				MimeType: "audio/mpeg",
			})
		}
		tracks = append(tracks, &track)
	}
	return &pb.GetListArtistTracksResponse{Artist: &pb.Artist{Id: result.Artist.ID, Name: result.Artist.Name}, Tracks: tracks}, nil

}
func (m *MusicService) GetTrack(ctx context.Context, request *pb.GetTrackRequest) (*pb.GetTrackResponse, error) {
	trackID, err := strconv.ParseInt(request.GetTrackId(), 10, 64)
	if err != nil || trackID <= 0 {
		return nil, status.Error(codes.InvalidArgument, "track_id must be a positive int64")
	}

	result, err := m.service.GetTrack(ctx, DTO.GetTrackRequest{TrackID: trackID})
	if err != nil {
		return nil, fmt.Errorf("get track: %w", err)
	}
	source := result.Track
	track := pb.Track{
		Id:           source.ID,
		Title:        source.Title,
		DurationMs:   source.DurationMs,
		Artists:      make([]*pb.Artist, 0, len(source.Artists)),
		Photos:       make([]*pb.TrackPhoto, 0, len(source.Photos)),
		AudioStreams: make([]*pb.PlaybackSource, 0, len(source.AudioStreams)),
	}
	for _, artist := range source.Artists {
		track.Artists = append(track.Artists, &pb.Artist{
			Id:   artist.ID,
			Name: artist.Name,
		})
	}

	for _, photo := range source.Photos {
		track.Photos = append(track.Photos, &pb.TrackPhoto{
			Name: photo.Name,
			Url:  photo.URL,
		})
	}

	for _, stream := range source.AudioStreams {
		track.AudioStreams = append(track.AudioStreams, &pb.PlaybackSource{
			Protocol: playbackProtocol(stream.Type),
			Url:      stream.URL,
			MimeType: "audio/mpeg",
		})
	}
	return &pb.GetTrackResponse{Track: &track}, nil
}
