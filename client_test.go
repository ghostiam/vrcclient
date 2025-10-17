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

	currentUserUUID, isSetUserUUID := os.LookupEnv("CURRENT_USER_UUID")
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

	version := "dev"
	if ghServer != "" && ghRepo != "" {
		version = ghServer + "/" + ghRepo + "@" + ghSha
	}

	t.Log("Version:", version)

	ctx := t.Context()

	c, err := New(WithIdentify("VRCClient-Go-Test", version, contactEmail))
	require.NoError(t, err)

	ac := c.RestoreAuth(AuthData{AuthCookie: authCookie, TwoFACookie: twoFACookie})

	// ac, err := c.AuthWith2FaSecret(t.Context(), username, password, "totpSecret)
	// require.NoError(t, err)
	// authData := ac.GetAuthData()
	// require.NotEmpty(t, authData.AuthCookie)
	// require.NotEmpty(t, authData.TwoFACookie)
	// t.Log(authData)

	ok, err := ac.CheckAuth(ctx)
	require.NoError(t, err)
	require.True(t, ok)

	user, err := ac.CurrentUser(ctx)
	require.NoError(t, err)
	//nolint:testifylint // Hide sensitive data.
	require.True(t, currentUserUUID == user.ID)

	userTupperUUID := "usr_c1644b5b-3ca4-45b4-97c6-a2a0de70d469"
	userTupper, err := ac.User(ctx, userTupperUUID)
	require.NoError(t, err)
	require.Equal(t, userTupperUUID, userTupper.ID)
	t.Log(spew.Sdump(userTupper))

	users, err := ac.UserSearch(ctx, userTupper.DisplayName, 3)
	require.NoError(t, err)
	require.NotEmpty(t, users)
	require.Equal(t, userTupperUUID, users[0].ID, spew.Sdump(users))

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
