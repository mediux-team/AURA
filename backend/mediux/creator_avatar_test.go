package mediux

import (
	"aura/cache"
	"aura/models"
	"testing"
)

func TestCreatorAvatarID(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/users/newcreator": `{"data":{"username":"NewCreator","avatar":{"id":"a1","extension":"png"}}}`,
		"/users/plain":      `{"data":{"username":"plain","avatar":null}}`,
	})
	profileAvatars.ids = map[string]profileAvatar{}
	previous := cache.MediuxCreators
	t.Cleanup(func() {
		cache.MediuxCreators = previous
		profileAvatars.ids = map[string]profileAvatar{}
	})
	cache.MediuxCreators = cache.Cache_NewMediuxCreatorCache()
	cache.MediuxCreators.StoreMediuxCreators([]models.MediuxCreatorInfo{{Username: "Listed", Avatar: "listed-avatar"}})

	// Listed creators come from the list, the others from their profile
	for username, want := range map[string]string{"Listed": "listed-avatar", "NewCreator": "a1", "plain": "", "gone": ""} {
		avatarID, Err := CreatorAvatarID(testContext(), username)
		if Err.Message != "" || avatarID != want {
			t.Errorf("%s avatar = %q, %s, want %q", username, avatarID, Err.Message, want)
		}
	}
	// Profiles are kept, even for creators MediUX doesn't have
	if len(profileAvatars.ids) != 3 || profileAvatars.ids["newcreator"].id != "a1" {
		t.Errorf("kept profiles = %+v", profileAvatars.ids)
	}
}
