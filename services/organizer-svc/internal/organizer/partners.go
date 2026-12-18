package organizer

import (
	"context"
	"net/url"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	orgv1 "github.com/UnknowUser0/golan-event/gen/go/golan/organizer/v1"
	"github.com/UnknowUser0/golan-event/pkg/audit"
)

// Partners are managed by super admins and shown on the public home page.

func (s *Server) ListPartners(ctx context.Context, _ *orgv1.ListPartnersRequest) (*orgv1.ListPartnersResponse, error) {
	rows, err := s.DB.Query(ctx, `SELECT id, name, logo_media_id, website_url FROM partners ORDER BY created_at, id LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	resp := &orgv1.ListPartnersResponse{}
	for rows.Next() {
		p := &orgv1.Partner{}
		if err := rows.Scan(&p.Id, &p.Name, &p.LogoMediaId, &p.WebsiteUrl); err != nil {
			return nil, err
		}
		resp.Partners = append(resp.Partners, p)
	}
	return resp, rows.Err()
}

// validPartner trims the fields and rejects anything that cannot be shown.
func validPartner(name, logo, site string) (string, string, string, error) {
	name, logo, site = strings.TrimSpace(name), strings.TrimSpace(logo), strings.TrimSpace(site)
	if n := len([]rune(name)); n < 2 || n > 80 {
		return "", "", "", status.Error(codes.InvalidArgument, "name must be 2-80 characters")
	}
	if logo == "" {
		return "", "", "", status.Error(codes.InvalidArgument, "a logo is required")
	}
	if site != "" {
		u, err := url.Parse(site)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || len(site) > 300 {
			return "", "", "", status.Error(codes.InvalidArgument, "website must be a valid http(s) address")
		}
	}
	return name, logo, site, nil
}

func (s *Server) CreatePartner(ctx context.Context, r *orgv1.CreatePartnerRequest) (*orgv1.CreatePartnerResponse, error) {
	c, err := s.requireSuperAdmin(ctx)
	if err != nil {
		return nil, err
	}
	name, logo, site, err := validPartner(r.GetName(), r.GetLogoMediaId(), r.GetWebsiteUrl())
	if err != nil {
		return nil, err
	}
	id := uuid.Must(uuid.NewV7()).String()
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO partners (id, name, logo_media_id, website_url) VALUES ($1, $2, $3, $4)`, id, name, logo, site); err != nil {
			return err
		}
		return audit.Record(ctx, tx, Name, c.Sub, "organizer.partner_create", "partner", id, map[string]any{"name": name})
	})
	if err != nil {
		return nil, err
	}
	return &orgv1.CreatePartnerResponse{Partner: &orgv1.Partner{Id: id, Name: name, LogoMediaId: logo, WebsiteUrl: site}}, nil
}

func (s *Server) UpdatePartner(ctx context.Context, r *orgv1.UpdatePartnerRequest) (*orgv1.UpdatePartnerResponse, error) {
	c, err := s.requireSuperAdmin(ctx)
	if err != nil {
		return nil, err
	}
	name, logo, site, err := validPartner(r.GetName(), r.GetLogoMediaId(), r.GetWebsiteUrl())
	if err != nil {
		return nil, err
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE partners SET name = $2, logo_media_id = $3, website_url = $4 WHERE id = $1`, r.GetId(), name, logo, site)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return status.Error(codes.NotFound, "partner not found")
		}
		return audit.Record(ctx, tx, Name, c.Sub, "organizer.partner_update", "partner", r.GetId(), map[string]any{"name": name})
	})
	if err != nil {
		return nil, err
	}
	return &orgv1.UpdatePartnerResponse{Partner: &orgv1.Partner{Id: r.GetId(), Name: name, LogoMediaId: logo, WebsiteUrl: site}}, nil
}

func (s *Server) DeletePartner(ctx context.Context, r *orgv1.DeletePartnerRequest) (*orgv1.DeletePartnerResponse, error) {
	c, err := s.requireSuperAdmin(ctx)
	if err != nil {
		return nil, err
	}
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM partners WHERE id = $1`, r.GetId())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return status.Error(codes.NotFound, "partner not found")
		}
		return audit.Record(ctx, tx, Name, c.Sub, "organizer.partner_delete", "partner", r.GetId(), nil)
	})
	if err != nil {
		return nil, err
	}
	return &orgv1.DeletePartnerResponse{}, nil
}
