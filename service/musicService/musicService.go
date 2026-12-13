package music

import (
	"VKOpenPlayer/service/musicService/DTO"
	R "VKOpenPlayer/service/musicService/repository"
	"context"
)

type MusicService struct {
	repo *R.Repository
}

func NewMusicService(r *R.Repository) *MusicService {
	return &MusicService{repo: r}
}
func (m *MusicService) Search(ctx context.Context, query string) (DTO.SearchResponse, error) {
	res, err := m.repo.Search(ctx, query)
	if err != nil {
		return DTO.SearchResponse{}, err
	}
	return *res, nil
}
func (m *MusicService) GetFollowTracksByUser(ctx context.Context, request DTO.GetFollowTracksByUserRequest) (DTO.GetFollowTracksByUserResponse, error) {
	result, err := m.repo.GetFollowTracksByUser(ctx, request)
	if err != nil {
		return DTO.GetFollowTracksByUserResponse{}, err
	}
	return result, nil
}

func (m *MusicService) DeleteFollowTrackByUser(ctx context.Context, request DTO.DeleteFollowTrackByUserRequest) error {
	_, err := m.repo.DeleteFollowTrackByUser(ctx, request)
	return err
}
func (m *MusicService) PutFollowTrackByUser(ctx context.Context, request DTO.PutFollowTrackByUserRequest) error {
	_, err := m.repo.PutFollowTrackByUser(ctx, request)

	return err
}
func (m *MusicService) GetListArtistTracks(ctx context.Context, request DTO.GetListArtistTracksRequest) (DTO.GetListArtistTracksResponse, error) {
	result, err := m.repo.GetListArtistTracks(ctx, request.ArtistID)
	if err != nil {
		return DTO.GetListArtistTracksResponse{}, err
	}
	return DTO.GetListArtistTracksResponse{Artist: result.Artist, Tracks: result.Tracks}, nil
}
func (m *MusicService) GetTrack(ctx context.Context, request DTO.GetTrackRequest) (DTO.GetTrackResponse, error) {
	result, err := m.repo.GetTrack(ctx, request.TrackID)
	if err != nil {
		return DTO.GetTrackResponse{}, err
	}
	return DTO.GetTrackResponse{Track: result}, nil
}
