package access

import (
	"github.com/stretchr/testify/require"
	"net/http"
	userdto "order-flow/internal/modules/user/infrastructure/dto"
	"order-flow/tests/testkit"
	"testing"
)

func Run(t *testing.T, kit *testkit.Kit) {
	for _, route := range []struct{ method, path string }{
		{"GET", "/user/info"}, {"GET", "/product"}, {"GET", "/product/unactive"},
		{"POST", "/product"}, {"DELETE", "/product/1"}, {"POST", "/order"},
		{"GET", "/order/history"}, {"GET", "/order/pending"},
		{"GET", "/order/00000000-0000-0000-0000-000000000000/detail"},
		{"DELETE", "/order/00000000-0000-0000-0000-000000000000/rejected"},
	} {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			t.Run("NO TOKEN ERROR", func(t *testing.T) {
				resp, err := kit.Do(route.method, route.path)
				require.NoError(t, err)
				kit.ErrorAssert(t, resp, http.StatusUnauthorized, "UNAUTHORIZATION")
			})
			t.Run("INVALID TOKEN ERROR", func(t *testing.T) {
				resp, err := kit.Do(route.method, route.path, testkit.Bearer("invalid-token"))
				require.NoError(t, err)
				kit.ErrorAssert(t, resp, http.StatusUnauthorized, "UNAUTHORIZATION")
			})
		})
	}
	for _, route := range []struct {
		method, path string
		user         *userdto.User
	}{
		{"POST", "/product", kit.ClientUser}, {"DELETE", "/product/1", kit.ClientUser},
		{"GET", "/product/unactive", kit.ClientUser}, {"POST", "/order", kit.SellerUser},
		{"GET", "/order/pending", kit.ClientUser},
	} {
		t.Run(route.method+" "+route.path+" PERMISSION ERROR", func(t *testing.T) {
			resp, err := kit.Do(route.method, route.path, testkit.As(route.user))
			require.NoError(t, err)
			kit.ErrorAssert(t, resp, http.StatusForbidden, "PERMISSION_DENIED")
		})
	}
}
