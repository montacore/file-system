package main

import (
	"fmt"
	"net/http"
	"os"
	"io"
	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
	"path/filepath"
	"mime"
)

func (cfg *apiConfig) handlerUploadThumbnail(w http.ResponseWriter, r *http.Request) {
	const maxMemory = 10 << 20
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}
	r.ParseMultipartForm(maxMemory)
	file, header, err := r.FormFile("thumbnail")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "unable to retrieve request", err)
		return
	}
	defer file.Close()

	value := header.Header.Get("Content-Type")
	t, _,  err := mime.ParseMediaType(value)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error parsing ", err)
		return
	}
	if t != "image/jpeg" && t != "image/png" {
		respondWithError(w, http.StatusUnsupportedMediaType, "unsupported media type", err)
		return
	}
	fileNameString := fmt.Sprintf("%s.%s", videoID, t)
	url := fmt.Sprintf("http://localhost:%s/assets/%s", cfg.port, fileNameString)
	result := filepath.Join(cfg.assetsRoot, fileNameString)
	video, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusNotFound,"unable to locate videoID ", err)
		return
	}
	if video.UserID != userID {
		respondWithError(w, http.StatusUnauthorized, "unauthorized", err)
		return
	}
	dst, err := os.Create(result)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error creating file", err)
		return
	}
	defer dst.Close()
	_, err = io.Copy(dst, file)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "error copying file", err)
		return 
	}
	//videoThumbnails[videoID] = thumbnail{data: data, mediaType: value}
	//url := fmt.Sprintf("http://localhost:%s/api/thumbnails/%s", cfg.port, videoID)
	video.ThumbnailURL = &url
	fmt.Println("uploading thumbnail for video", videoID, "by user", userID)

	// TODO: implement the upload here
	err = cfg.db.UpdateVideo(video)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "couldn't save", err)
		return
	}
	respondWithJSON(w, http.StatusOK, video)
}
