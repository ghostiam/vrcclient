package vrcclient

import (
	"os"
	"testing"

	"github.com/davecgh/go-spew/spew"
	"github.com/stretchr/testify/require"
)

//nolint:paralleltest,gocritic
func TestClient(t *testing.T) {
	// VRChatRU
	const groupID = "grp_33d3fab1-5abd-49c1-b94b-ecd889a2e472"

	authCookie, isSetAuthCookie := os.LookupEnv("AUTH_COOKIE")
	if !isSetAuthCookie {
		t.Skip("AUTH_COOKIE not set")
	}

	twoFACookie, isSetTwoFACookie := os.LookupEnv("TWO_FACTOR_AUTH_COOKIE")
	if !isSetTwoFACookie {
		t.Skip("TWO_FACTOR_AUTH_COOKIE not set")
	}

	userUUID, isSetUserUUID := os.LookupEnv("USER_UUID")
	if !isSetUserUUID {
		t.Skip("USER_UUID not set")
	}

	contactEmail, isSetContactEmail := os.LookupEnv("CONTACT_EMAIL")
	if !isSetContactEmail {
		t.Skip("CONTACT_EMAIL not set")
	}

	ghSha := os.Getenv("GITHUB_SHA")
	ghServer := os.Getenv("GITHUB_SERVER_URL")
	ghRepo := os.Getenv("GITHUB_REPOSITORY")

	info := "dev"
	if ghSha != "" {
		info = ghSha
	}
	if ghServer != "" && ghRepo != "" {
		info = ghServer + "/" + ghRepo + "@" + info
	}
	userAgent := "VRCClient-Go/" + info + " (contact: " + contactEmail + ")"

	t.Log("UserAgent:", userAgent)

	ctx := t.Context()

	c := New(WithUserAgent(userAgent))
	ac := c.RestoreAuth(authCookie, twoFACookie)

	// ac, err := c.AuthWith2FA(t.Context(), UserPass{
	// 	Username: "",
	// 	Password: "",
	// },
	// 	"",
	// )
	// require.NoError(t, err)
	// authCookie, twoFACookie := ac.GetAuthCookies()
	// require.NotEmpty(t, authCookie)
	// require.NotEmpty(t, twoFACookie)
	// t.Log(authCookie, twoFACookie)

	ok, err := ac.CheckAuth(ctx)
	require.NoError(t, err)
	require.True(t, ok)

	user, err := ac.CurrentUser(ctx)
	require.NoError(t, err)
	//nolint:testifylint // Hide sensitive data.
	require.True(t, userUUID == user.ID)

	group, err := ac.Group(ctx, groupID)
	require.NoError(t, err)
	require.Equal(t, groupID, group.ID)
	t.Log(spew.Sdump(group))

	groupCalendar, err := ac.GroupCalendar(ctx, groupID)
	require.NoError(t, err)
	t.Log(spew.Sdump(groupCalendar))

	groupPosts, err := ac.GroupPosts(ctx, groupID, 10, 0)
	require.NoError(t, err)
	t.Log(spew.Sdump(groupPosts))

	notifications, err := ac.Notifications(ctx)
	require.NoError(t, err)
	t.Log(spew.Sdump(notifications))

	// err = ac.DeleteNotification(ctx, notifications[0].ID)
	// require.NoError(t, err)

	// err = ac.ClearNotification(ctx)
	// require.NoError(t, err)
}
