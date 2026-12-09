package acrcloud

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/elianiva/meiro/internal/game/recognition"
)

type Config struct {
	Host         string
	AccessKey    string
	AccessSecret string
	Client       *http.Client
}

type Recognizer struct {
	cfg Config
}

func New(cfg Config) (*Recognizer, error) {
	if strings.TrimSpace(cfg.Host) == "" || strings.TrimSpace(cfg.AccessKey) == "" || cfg.AccessSecret == "" {
		return nil, errors.New("ACRCloud needs a host, access key and access secret")
	}
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: 20 * time.Second}
	}
	return &Recognizer{cfg: cfg}, nil
}

type flexFloat float64

func (f *flexFloat) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		value, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return err
		}
		*f = flexFloat(value)
		return nil
	}
	var value float64
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = flexFloat(value)
	return nil
}

type hit struct {
	Title   string `json:"title"`
	Artists []struct {
		Name string `json:"name"`
	} `json:"artists"`
	Acrid            string    `json:"acrid"`
	Score            flexFloat `json:"score"`
	ExternalMetadata struct {
		YouTube struct {
			Vid string `json:"vid"`
		} `json:"youtube"`
	} `json:"external_metadata"`
}

type response struct {
	Status struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	} `json:"status"`
	Metadata struct {
		Humming []hit `json:"humming"`
		Music   []hit `json:"music"`
	} `json:"metadata"`
}

func (r *Recognizer) Recognize(ctx context.Context, wav []byte) ([]recognition.Candidate, error) {
	const uri = "/v1/identify"
	const dataType = "audio"
	const signatureVersion = "1"
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	message := strings.Join([]string{http.MethodPost, uri, r.cfg.AccessKey, dataType, signatureVersion, timestamp}, "\n")
	mac := hmac.New(sha1.New, []byte(r.cfg.AccessSecret))
	mac.Write([]byte(message))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("sample", "sample.wav")
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(wav); err != nil {
		return nil, err
	}
	for key, value := range map[string]string{
		"sample_bytes":      strconv.Itoa(len(wav)),
		"access_key":        r.cfg.AccessKey,
		"timestamp":         timestamp,
		"signature":         signature,
		"data_type":         dataType,
		"signature_version": signatureVersion,
	} {
		if err := writer.WriteField(key, value); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	host := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(r.cfg.Host), "https://"), "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://"+host+uri, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	res, err := r.cfg.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("ACRCloud returned HTTP %d", res.StatusCode)
	}
	var parsed response
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&parsed); err != nil {
		return nil, err
	}
	if parsed.Status.Code != 0 {
		return nil, fmt.Errorf("ACRCloud: %s", parsed.Status.Msg)
	}

	candidates := make([]recognition.Candidate, 0, len(parsed.Metadata.Humming)+len(parsed.Metadata.Music))
	for _, group := range [][]hit{parsed.Metadata.Humming, parsed.Metadata.Music} {
		for _, h := range group {
			candidate := recognition.Candidate{
				VideoID: h.ExternalMetadata.YouTube.Vid,
				Title:   h.Title,
				Score:   float64(h.Score),
			}
			if len(h.Artists) > 0 {
				candidate.Artist = h.Artists[0].Name
			}
			candidates = append(candidates, candidate)
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].Score > candidates[j].Score })
	return candidates, nil
}
