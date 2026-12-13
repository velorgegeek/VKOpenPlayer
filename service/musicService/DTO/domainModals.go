package DTO

type PlaybackSourceDTO struct {
	URL  string `json:"URL"`
	Type string `json:"type"`
}
type PhotoDTO struct {
	Name string `json:"name"`
	URL  string `json:"URL"`
}
type ArtistDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type TrackDTO struct {
	ID           string              `json:"id"`
	Title        string              `json:"title"`
	Artists      []ArtistDTO         `json:"artists"`
	DurationMs   uint64              `json:"durations_ms"`
	Photos       []PhotoDTO          `json:"photo"`
	AudioStreams []PlaybackSourceDTO `json:"audio_stream"`
}

type PlaylistDTO struct {
	ID             string     `json:"id"`
	Title          string     `json:"title"`
	SubTitle       string     `json:"sub_title"`
	vk_playlist_id int64      `json:"vk_palylist_id"`
	ImageURL       string     `json:"image_url"`
	tracks         []TrackDTO `json"tracks"`
}

// User id take from JWT Token
type SearchDTO struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
}
type SearchResponse struct {
	Result *[]SearchDTO
}
type DeleteFollowTrackByUserRequest struct {
	TrackID int64
	UserID  int64
}
type PutFollowTrackByUserRequest struct {
	TrackID int64
	UserID  int64
}

type GetFollowTracksByUserRequest struct {
	UserID int64
}
type GetFollowTracksByUserResponse struct {
	Tracks *[]TrackDTO
}
type GetListArtistTracksRequest struct {
	ArtistID int64 `json:"artist_id"`
}

type GetListArtistTracksResponse struct {
	Artist ArtistDTO
	Tracks *[]TrackDTO
}

type GetTrackRequest struct {
	TrackID int64
}
type GetTrackResponse struct {
	Track TrackDTO
}

type GetTracksInPlaylistRequest struct {
	PlaylistID int64
}
type GetTracksInPlaylistResponse struct {
	PlaylistID int64
	Tracks     []TrackDTO
}
