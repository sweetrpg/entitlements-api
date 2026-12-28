package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sweetrpg/authz-client.go/authz"
	"github.com/sweetrpg/entitlements-api/catalog"
	"github.com/sweetrpg/entitlements-api/constants"
	"github.com/sweetrpg/entitlements-api/models"
)

// MyEntitlementVO is one catalog key with the caller's effective value. It carries no grant
// source, override reason or usage: those are admin information.
type MyEntitlementVO struct {
	Key         string         `json:"key"`
	Type        models.KeyType `json:"type"`
	Value       any            `json:"value"`
	Description string         `json:"description,omitempty"`
}

// MyEntitlementsVO is the response to the caller's own entitlement listing.
type MyEntitlementsVO struct {
	Entitlements []MyEntitlementVO `json:"entitlements"`
}

// setupMeHandlers registers the caller's own views. Like the check routes, the answer is always
// about the verified bearer's user and no user ID is accepted from the request (PADR-0037).
func setupMeHandlers(g *gin.Engine, svc *catalog.Service, client *authz.Client) {
	s := g.Group("/me", authz.RequireAnyRole(client, constants.ServiceName, anyRole...))

	s.GET("/entitlements", myEntitlements(svc))
}

// myEntitlements lists every catalog key with the caller's effective value.
//
//	@Summary		List the caller's entitlements
//	@Description	Every catalog key with the verified caller's effective value (overrides applied, limits clamped to the key's maximum). Grant sources, override reasons and usage are never included. No user ID is accepted.
//	@Tags			me
//	@Produce		json
//	@Success		200	{object}	MyEntitlementsVO
//	@Failure		401	{object}	vo.ErrorVO
//	@Router			/me/entitlements [get]
func myEntitlements(svc *catalog.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		results, err := svc.CheckAll(c.Request.Context(), authz.Viewer(c))
		if err != nil {
			writeError(c, err)
			return
		}
		out := MyEntitlementsVO{Entitlements: make([]MyEntitlementVO, len(results))}
		for i, r := range results {
			out.Entitlements[i] = MyEntitlementVO{Key: r.Key, Type: r.Type, Value: models.FormatValue(r.Type, r.Value), Description: r.Description}
		}
		c.Header("Cache-Control", "private, no-store")
		c.JSON(http.StatusOK, out)
	}
}
