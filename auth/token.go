package auth

import (
	"context"
	"strings"

	"github.com/whalesky-labs/doudian-sdk-golang/internal/api"
)

// CreateTokenByShopID authorizes a self-operated shop. IDs are decimal strings.
func (s *Service) CreateTokenByShopID(ctx context.Context, shopID string) (*CreateResult, error) {
	if shopID == "" || strings.Trim(shopID, "0123456789") != "" {
		return nil, &api.ValidationError{Field: "shop_id"}
	}
	empty := ""
	result, err := s.Create(ctx, &CreateParams{GrantType: "authorization_self", ShopID: &shopID, Code: &empty})
	if err != nil {
		return nil, err
	}
	if result.ShopID != "" && string(result.ShopID) != shopID {
		return nil, &api.DecodeError{Field: "shop_id"}
	}
	if err := validateToken(result.AccessToken, result.ExpiresIn); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateTokenByCode exchanges an authorization code for a token.
func (s *Service) CreateTokenByCode(ctx context.Context, code string) (*CreateResult, error) {
	if strings.TrimSpace(code) == "" {
		return nil, &api.ValidationError{Field: "code"}
	}
	result, err := s.Create(ctx, &CreateParams{GrantType: "authorization_code", Code: &code})
	if err != nil {
		return nil, err
	}
	if err := validateToken(result.AccessToken, result.ExpiresIn); err != nil {
		return nil, err
	}
	return result, nil
}

// RefreshToken preserves the supplied refresh token if the provider omits its replacement.
func (s *Service) RefreshToken(ctx context.Context, token string) (*RefreshResult, error) {
	if strings.TrimSpace(token) == "" {
		return nil, &api.ValidationError{Field: "refresh_token"}
	}
	result, err := s.Refresh(ctx, &RefreshParams{GrantType: "refresh_token", RefreshToken: token})
	if err != nil {
		return nil, err
	}
	if err := validateToken(result.AccessToken, result.ExpiresIn); err != nil {
		return nil, err
	}
	if result.RefreshToken == "" {
		result.RefreshToken = token
	}
	return result, nil
}

func validateToken(token string, expires int64) error {
	if strings.TrimSpace(token) == "" {
		return &api.DecodeError{Field: "access_token"}
	}
	if expires <= 0 {
		return &api.DecodeError{Field: "expires_in"}
	}
	return nil
}
