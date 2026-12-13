package repository

import (
	DTO "VKOpenPlayer/service/musicService/DTO"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TrackDatabase interface {
	GetTrack(ctx context.Context, id int64) (DTO.TrackDTO, error)
	GetListArtistTracks(ctx context.Context, id int64) (DTO.GetListArtistTracksResponse, error)
	GetFollowTracksByUser(ctx context.Context, request DTO.GetFollowTracksByUserRequest) (DTO.GetFollowTracksByUserResponse, error)
	PutFollowTrackByUser(ctx context.Context, request DTO.PutFollowTrackByUserRequest) error
	DeleteFollowTrackByUser(ctx context.Context, request DTO.DeleteFollowTrackByUserRequest) error
	//GetTracksInPlaylist(ctx context.Context, request DTO.GetTracksInPlaylistRequest) (DTO.GetTracksInPlaylistResponse, error)
}

type MusicRepository struct {
	pool *pgxpool.Pool
}

func NewMusicRepository(p *pgxpool.Pool) *MusicRepository {
	return &MusicRepository{pool: p}
}

// func (m *MusicRepository) GetTracksInPlaylist(ctx context.Context, request DTO.GetTracksInPlaylistRequest) (DTO.GetTracksInPlaylistResponse, error) {
// 	const query = `SELECT tp.playlist_id::text,
// t.id::text as track_id,
// t.title,
// t.durations_ms,
//     COALESCE(
//                 (
//                     SELECT jsonb_agg(
//                         jsonb_build_object(
//                             'name', p.name,
//                             'url', p."URL"
//                         )
//                         ORDER BY p.name
//                     )
//                     FROM public."Track_photo" AS p
//                     WHERE p.track_id = t.id
//                 ),
//                 '[]'::jsonb
//             ) AS photo,

//             COALESCE(
//                 (
//                     SELECT jsonb_agg(
//                         jsonb_build_object(
//                             'url', s."URL",
//                             'type', COALESCE(typ.name, '')
//                         )
//                         ORDER BY s.id
//                     )
//                     FROM public."Audio_stream" AS s
//                     LEFT JOIN public.type_audio_stream AS typ
//                         ON typ.id = s.type_id
//                     WHERE s.track_id = t.id
//                 ),
//                 '[]'::jsonb
//             ) AS audio_stream,

//             COALESCE(
//                 (
//                     SELECT jsonb_agg(
//                         jsonb_build_object(
//                             'id', a.id::text,
//                             'name', a.name
//                         )
//                         ORDER BY a.id
//                     )
//                     FROM public."Artisists" AS ta
//                     JOIN public."Artist" AS a
//                         ON a.id = ta.artist_id
//                     WHERE ta.track_id = t.id
//                 ),
//                 '[]'::jsonb
//             ) AS artists
// 		FROM public."Track" as t

//	        INNER JOIN public."TrackInPlaylist" AS tp ON t.id = tp.track_id
//	        WHERE tp.Playlist_id = 1
//	            AND NOT EXISTS(
//	            SELECT 1
//	            FROM public."TemporaryPlaylistUser" as temp
//	            WHERE temp.playlist_id = tp.playlist_id
//	        )
//	    `
//	    return nil,false
//	}
func (m *MusicRepository) DeleteFollowTrackByUser(ctx context.Context, request DTO.DeleteFollowTrackByUserRequest) (bool, error) {
	const query = `DELETE public."UserTracks
    WHERE user_id= $1 AND track_id = &2`
	_, err := m.pool.Exec(ctx, query, request.UserID, request.TrackID)
	if err != nil {
		return false, err
	}
	return true, nil
}
func (m *MusicRepository) PutFollowTrackByUser(ctx context.Context, request DTO.PutFollowTrackByUserRequest) (bool, error) {
	const query = `INSERT INTO public."UserTracks" (user_id,track_id) 
    VALUES($1,$2) ON CONFLICT (user_id, track_id) DO NOTHING;`
	_, err := m.pool.Exec(
		ctx,
		query,
		request.UserID,
		request.TrackID)
	if err != nil {
		return false, err
	}
	return true, nil

}
func (m *MusicRepository) GetFollowTracksByUser(ctx context.Context, request DTO.GetFollowTracksByUserRequest) (DTO.GetFollowTracksByUserResponse, error) {
	const query = `
        SELECT
            t.id::text,
            t.title,
            t.durations_ms,

            COALESCE(
                (
                    SELECT jsonb_agg(
                        jsonb_build_object(
                            'name', p.name,
                            'url', p."URL"
                        )
                        ORDER BY p.name
                    )
                    FROM public."Track_photo" AS p
                    WHERE p.track_id = t.id
                ),
                '[]'::jsonb
            ) AS photo,

            COALESCE(
                (
                    SELECT jsonb_agg(
                        jsonb_build_object(
                            'url', s."URL",
                            'type', COALESCE(typ.name, '')
                        )
                        ORDER BY s.id
                    )
                    FROM public."Audio_stream" AS s
                    LEFT JOIN public.type_audio_stream AS typ
                        ON typ.id = s.type_id
                    WHERE s.track_id = t.id
                ),
                '[]'::jsonb
            ) AS audio_stream,

            COALESCE(
                (
                    SELECT jsonb_agg(
                        jsonb_build_object(
                            'id', a.id::text,
                            'name', a.name
                        )
                        ORDER BY a.id
                    )
                    FROM public."Artisists" AS ta
                    JOIN public."Artist" AS a
                        ON a.id = ta.artist_id
                    WHERE ta.track_id = t.id
                ),
                '[]'::jsonb
            ) AS artists
		FROM public."Track" as t

        INNER JOIN public."UserTracks" AS u ON t.id = u.track_id
        WHERE u.user_id = $1
        `
	rows, err := m.pool.Query(ctx, query, request.UserID)
	if err != nil {
		return DTO.GetFollowTracksByUserResponse{}, fmt.Errorf("query saved tracks: %w", err)
	}
	defer rows.Close()
	tracks := make([]DTO.TrackDTO, 0)
	for rows.Next() {
		var track DTO.TrackDTO

		if err := rows.Scan(
			&track.ID,
			&track.Title,
			&track.DurationMs,
			&track.Photos,
			&track.AudioStreams,
			&track.Artists,
		); err != nil {
			return DTO.GetFollowTracksByUserResponse{},
				fmt.Errorf("scan saved track: %w", err)
		}

		tracks = append(tracks, track)
	}

	if err := rows.Err(); err != nil {
		return DTO.GetFollowTracksByUserResponse{},
			fmt.Errorf("read saved tracks: %w", err)
	}

	return DTO.GetFollowTracksByUserResponse{Tracks: &tracks}, nil

}
func (m *MusicRepository) GetListArtistTracks(ctx context.Context, id int64) (DTO.GetListArtistTracksResponse, error) {
	const query = `SELECT
            artist.id::text,
            artist.name,

            COALESCE(
                (
                    SELECT jsonb_agg(
                        jsonb_build_object(
                            'id', t.id::text,
                            'title', t.title,
                            'durations_ms', t.durations_ms,

                            'photo', COALESCE(
                                (
                                    SELECT jsonb_agg(
                                        jsonb_build_object(
                                            'name', p.name,
                                            'URL', p."URL"
                                        )
                                        ORDER BY p.name
                                    )
                                    FROM public."Track_photo" AS p
                                    WHERE p.track_id = t.id
                                ),
                                '[]'::jsonb
                            ),

                            'audio_stream', COALESCE(
                                (
                                    SELECT jsonb_agg(
                                        jsonb_build_object(
                                            'URL', s."URL",
                                            'type', COALESCE(typ.name, '')
                                        )
                                        ORDER BY s.id
                                    )
                                    FROM public."Audio_stream" AS s
                                    LEFT JOIN public.type_audio_stream AS typ
                                        ON typ.id = s.type_id
                                    WHERE s.track_id = t.id
                                ),
                                '[]'::jsonb
                            ),

                            'artists', COALESCE(
                                (
                                    SELECT jsonb_agg(
                                        jsonb_build_object(
                                            'id', coauthor.id::text,
                                            'name', coauthor.name
                                        )
                                        ORDER BY coauthor.id
                                    )
                                    FROM public."Artisists" AS links
                                    JOIN public."Artist" AS coauthor
                                        ON coauthor.id = links.artist_id
                                    WHERE links.track_id = t.id
                                ),
                                '[]'::jsonb
                            )
                        )
                        ORDER BY t.id DESC
                    )
                    FROM (
                        SELECT
                            track.id,
                            track.title,
                            track.durations_ms
                        FROM public."Track" AS track
                        JOIN public."Artisists" AS filter_link
                            ON filter_link.track_id = track.id
                        WHERE filter_link.artist_id = artist.id
                        ORDER BY track.id DESC
                       ` +
		//LIMIT $2 OFFSET $3 TODO
		`
                       
                    ) AS t
                ),
                '[]'::jsonb
            ) AS tracks

        FROM public."Artist" AS artist
        WHERE artist.id = $1`

	response := DTO.GetListArtistTracksResponse{}

	result := m.pool.QueryRow(ctx, query, id)
	err := result.Scan(&response.Artist.ID,
		&response.Artist.Name,
		&response.Tracks)

	if err != nil {
		return DTO.GetListArtistTracksResponse{}, fmt.Errorf("get artist %d tracks: %w", id, err)
	}
	return response, nil

}

func (m *MusicRepository) GetTrack(
	ctx context.Context,
	id int64,
) (DTO.TrackDTO, error) {
	const query = `
        SELECT
            t.id::text,
            t.title,
            t.durations_ms,

            COALESCE(
                (
                    SELECT jsonb_agg(
                        jsonb_build_object(
                            'name', p.name,
                            'url', p."URL"
                        )
                        ORDER BY p.name
                    )
                    FROM public."Track_photo" AS p
                    WHERE p.track_id = t.id
                ),
                '[]'::jsonb
            ) AS photo,

            COALESCE(
                (
                    SELECT jsonb_agg(
                        jsonb_build_object(
                            'url', s."URL",
                            'type', COALESCE(typ.name, '')
                        )
                        ORDER BY s.id
                    )
                    FROM public."Audio_stream" AS s
                    LEFT JOIN public.type_audio_stream AS typ
                        ON typ.id = s.type_id
                    WHERE s.track_id = t.id
                ),
                '[]'::jsonb
            ) AS audio_stream,

            COALESCE(
                (
                    SELECT jsonb_agg(
                        jsonb_build_object(
                            'id', a.id::text,
                            'name', a.name
                        )
                        ORDER BY a.id
                    )
                    FROM public."Artisists" AS ta
                    JOIN public."Artist" AS a
                        ON a.id = ta.artist_id
                    WHERE ta.track_id = t.id
                ),
                '[]'::jsonb
            ) AS artists

        FROM public."Track" AS t
        WHERE t.id = $1
    `

	var track DTO.TrackDTO

	err := m.pool.QueryRow(ctx, query, id).Scan(
		&track.ID,
		&track.Title,
		&track.DurationMs,
		&track.Photos,
		&track.AudioStreams,
		&track.Artists,
	)
	if err != nil {
		// Обёртка сохраняет возможность проверки:
		// errors.Is(err, pgx.ErrNoRows).
		return DTO.TrackDTO{}, fmt.Errorf("get track %d: %w", id, err)
	}

	return track, nil
}

type Repository struct {
	*MusicRepository
	Searcher
}
