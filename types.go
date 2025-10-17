//go:generate go-enum --lower --nocase -f=$GOFILE --names --marshal --alias .:_ # github.com/abice/go-enum
//nolint:tagliatelle
package vrcclient

import (
	"strings"
	"time"
)

type fixable interface {
	fix()
}

type UserBadge struct {
	AssignedAt       time.Time `json:"assignedAt"`
	BadgeDescription string    `json:"badgeDescription"`
	BadgeID          string    `json:"badgeId"`
	BadgeImageURL    string    `json:"badgeImageUrl"`
	BadgeName        string    `json:"badgeName"`
	Hidden           bool      `json:"hidden"`
	Showcased        bool      `json:"showcased"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type User struct {
	AgeVerificationStatus          string       `json:"ageVerificationStatus"`
	AgeVerified                    bool         `json:"ageVerified"`
	AllowAvatarCopying             bool         `json:"allowAvatarCopying"`
	Badges                         []*UserBadge `json:"badges"`
	Bio                            string       `json:"bio"`
	BioLinks                       []string     `json:"bioLinks"`
	CurrentAvatarImageURL          string       `json:"currentAvatarImageUrl"`
	CurrentAvatarThumbnailImageURL string       `json:"currentAvatarThumbnailImageUrl"`
	CurrentAvatarTags              []string     `json:"currentAvatarTags"`
	DateJoined                     string       `json:"date_joined"`
	DeveloperType                  string       `json:"developerType"`
	DisplayName                    string       `json:"displayName"`
	FriendKey                      string       `json:"friendKey"`
	FriendRequestStatus            string       `json:"friendRequestStatus"`
	ID                             string       `json:"id"`
	InstanceID                     string       `json:"instanceId"`
	IsFriend                       bool         `json:"isFriend"`
	LastActivity                   string       `json:"last_activity"`
	LastLogin                      string       `json:"last_login"`
	LastMobile                     string       `json:"last_mobile"`
	LastPlatform                   Platform     `json:"last_platform"`
	Location                       string       `json:"location"`
	Note                           string       `json:"note"`
	Platform                       string       `json:"platform"`
	ProfilePicOverride             string       `json:"profilePicOverride"`
	ProfilePicOverrideThumbnail    string       `json:"profilePicOverrideThumbnail"`
	Pronouns                       string       `json:"pronouns"`
	State                          string       `json:"state"`
	Status                         string       `json:"status"`
	StatusDescription              string       `json:"statusDescription"`
	Tags                           []string     `json:"tags"`
	TravelingToInstance            string       `json:"travelingToInstance"`
	TravelingToLocation            string       `json:"travelingToLocation"`
	TravelingToWorld               string       `json:"travelingToWorld"`
	UserIcon                       string       `json:"userIcon"`
	Username                       string       `json:"username"`
	WorldID                        string       `json:"worldId"`
}

func (u *User) fix() {
	u.Bio = fixChars(u.Bio)
	u.DisplayName = fixChars(u.DisplayName)
	u.Location = fixChars(u.Location)
	u.Note = fixChars(u.Note)
	u.Pronouns = fixChars(u.Pronouns)
	u.StatusDescription = fixChars(u.StatusDescription)
}

type UserSearchResponse []*UserSearch

func (u UserSearchResponse) fix() {
	for i := range u {
		u[i].fix()
	}
}

type UserSearch struct {
	Bio                            string   `json:"bio"`
	BioLinks                       []string `json:"bioLinks"`
	CurrentAvatarImageURL          string   `json:"currentAvatarImageUrl"`
	CurrentAvatarThumbnailImageURL string   `json:"currentAvatarThumbnailImageUrl"`
	CurrentAvatarTags              []string `json:"currentAvatarTags"`
	DeveloperType                  string   `json:"developerType"`
	DisplayName                    string   `json:"displayName"`
	ID                             string   `json:"id"`
	IsFriend                       bool     `json:"isFriend"`
	LastPlatform                   Platform `json:"last_platform"`
	ProfilePicOverride             string   `json:"profilePicOverride"`
	Pronouns                       string   `json:"pronouns"`
	Status                         string   `json:"status"`
	StatusDescription              string   `json:"statusDescription"`
	Tags                           []string `json:"tags"`
	UserIcon                       string   `json:"userIcon"`
}

func (u *UserSearch) fix() {
	u.Bio = fixChars(u.Bio)
	u.DisplayName = fixChars(u.DisplayName)
	u.Pronouns = fixChars(u.Pronouns)
	u.StatusDescription = fixChars(u.StatusDescription)
}

// Platform enum.
// ENUM(
// StandaloneWindows // Windows
// Android
// iOS
// ).
type Platform string

func (p Platform) FullName() string {
	v := map[Platform]string{
		PlatformStandaloneWindows: "Windows",
		PlatformAndroid:           "Android",
		PlatformIOS:               "iOS",
	}
	return v[p]
}

// Language enum.
// ENUM(
// eng // English
// kor // 한국어
// rus // Русский
// spa // Español
// por // Português
// zho // 中文
// deu // Deutsch
// jpn // 日本語
// fra // Français
// swe // Svenska
// nld // Nederlands
// pol // Polski
// dan // Dansk
// nor // Norsk
// ita // Italiano
// tha // ภาษาไทย
// fin // Suomi
// hun // Magyar
// ces // Čeština
// tur // Türkçe
// ara // العربية
// ron // Română
// vie // Tiếng Việt
// ukr // украї́нська
// ase // American Sign Language
// bfi // British Sign Language
// dse // Dutch Sign Language
// fsl // French Sign Language
// jsl // Japanese Sign Language
// kvk // Korean Sign Language
// ).
type Language string

//nolint:gosmopolitan
func (l Language) FullName() string {
	v := map[Language]string{
		LanguageEng: "English",
		LanguageKor: "한국어",
		LanguageRus: "Русский",
		LanguageSpa: "Español",
		LanguagePor: "Português",
		LanguageZho: "中文",
		LanguageDeu: "Deutsch",
		LanguageJpn: "日本語",
		LanguageFra: "Français",
		LanguageSwe: "Svenska",
		LanguageNld: "Nederlands",
		LanguagePol: "Polski",
		LanguageDan: "Dansk",
		LanguageNor: "Norsk",
		LanguageIta: "Italiano",
		LanguageTha: "ภาษาไทย",
		LanguageFin: "Suomi",
		LanguageHun: "Magyar",
		LanguageCes: "Čeština",
		LanguageTur: "Türkçe",
		LanguageAra: "العربية",
		LanguageRon: "Română",
		LanguageVie: "Tiếng Việt",
		LanguageUkr: "украї́нська",
		LanguageAse: "American Sign Language",
		LanguageBfi: "British Sign Language",
		LanguageDse: "Dutch Sign Language",
		LanguageFsl: "French Sign Language",
		LanguageJsl: "Japanese Sign Language",
		LanguageKvk: "Korean Sign Language",
	}
	return v[l]
}

// GroupCalendarCategory enum.
// ENUM(
// music // Music - Music Listening & Parties.
// gaming // Gaming - Casual Games & Tournaments.
// hangout // Hangout - Meetups & Meetings.
// exploration // Exploring - World Hopping & Adventuring.
// avatars // Avatars - Avatar Trading & Showcases.
// film_media // Film & Media - Video Watching & Discussion.
// dance // Dance - Practice & Dance-offs.
// roleplaying // Roleplaying - Roleplay & Discussion.
// performance // Performance - Theatre & Live Concerts.
// wellness // Wellness - Fitness & Mindfulness.
// arts // Arts - Art Creation & Enjoyment.
// education // Education - Teaching & Learning.
// other // Other - Something Else!
// ).
type GroupCalendarCategory string

func (c GroupCalendarCategory) FullName() string {
	v := map[GroupCalendarCategory]string{
		GroupCalendarCategoryMusic:       "Music",
		GroupCalendarCategoryGaming:      "Gaming",
		GroupCalendarCategoryHangout:     "Hangout",
		GroupCalendarCategoryExploration: "Exploring",
		GroupCalendarCategoryAvatars:     "Avatars",
		GroupCalendarCategoryFilmMedia:   "Film & Media",
		GroupCalendarCategoryDance:       "Dance",
		GroupCalendarCategoryRoleplaying: "Roleplaying",
		GroupCalendarCategoryPerformance: "Performance",
		GroupCalendarCategoryWellness:    "Wellness",
		GroupCalendarCategoryArts:        "Arts",
		GroupCalendarCategoryEducation:   "Education",
		GroupCalendarCategoryOther:       "Other",
	}
	name, ok := v[c]
	if !ok {
		return string(c)
	}
	return name
}

func (c GroupCalendarCategory) Description() string {
	v := map[GroupCalendarCategory]string{
		GroupCalendarCategoryMusic:       "Music Listening & Parties.",
		GroupCalendarCategoryGaming:      "Casual Games & Tournaments.",
		GroupCalendarCategoryHangout:     "Meetups & Meetings.",
		GroupCalendarCategoryExploration: "World Hopping & Adventuring.",
		GroupCalendarCategoryAvatars:     "Avatar Trading & Showcases.",
		GroupCalendarCategoryFilmMedia:   "Video Watching & Discussion.",
		GroupCalendarCategoryDance:       "Practice & Dance-offs.",
		GroupCalendarCategoryRoleplaying: "Roleplay & Discussion.",
		GroupCalendarCategoryPerformance: "Theatre & Live Concerts.",
		GroupCalendarCategoryWellness:    "Fitness & Mindfulness.",
		GroupCalendarCategoryArts:        "Art Creation & Enjoyment.",
		GroupCalendarCategoryEducation:   "Teaching & Learning.",
		GroupCalendarCategoryOther:       "Something Else!",
	}
	return v[c]
}

type Group struct {
	BannerID            string     `json:"bannerId"`
	BannerURL           string     `json:"bannerURL"`
	CreatedAt           time.Time  `json:"createdAt"`
	Description         string     `json:"description"`
	Discriminator       string     `json:"discriminator"`
	IconID              string     `json:"iconId"`
	IconURL             string     `json:"iconURL"`
	ID                  string     `json:"id"`
	IsVerified          bool       `json:"isVerified"`
	JoinState           string     `json:"joinState"`
	Languages           []Language `json:"languages"`
	Links               []string   `json:"links"`
	MemberCount         int        `json:"memberCount"`
	MemberCountSyncedAt time.Time  `json:"memberCountSyncedAt"`
	MembershipStatus    string     `json:"membershipStatus"`
	Name                string     `json:"name"`
	OnlineMemberCount   int        `json:"onlineMemberCount"`
	OwnerID             string     `json:"ownerId"`
	Privacy             string     `json:"privacy"`
	Rules               string     `json:"rules"`
	ShortCode           string     `json:"shortCode"`
	Tags                []string   `json:"tags"`
}

func (r *Group) fix() {
	r.Description = fixChars(r.Description)
	r.Name = fixChars(r.Name)
	r.Rules = fixChars(r.Rules)
}

type GroupSearchResponse []*GroupSearch

func (r GroupSearchResponse) fix() {
	for i := range r {
		r[i].fix()
	}
}

type GroupSearch struct {
	BannerID         string    `json:"bannerId"`
	BannerURL        string    `json:"bannerUrl"`
	CreatedAt        time.Time `json:"createdAt"`
	Description      string    `json:"description"`
	Discriminator    string    `json:"discriminator"`
	IconID           string    `json:"iconId"`
	IconURL          string    `json:"iconUrl"`
	ID               string    `json:"id"`
	IsSearchable     bool      `json:"isSearchable"`
	MemberCount      int       `json:"memberCount"`
	MembershipStatus string    `json:"membershipStatus"`
	Name             string    `json:"name"`
	OwnerID          string    `json:"ownerId"`
	Rules            string    `json:"rules"`
	ShortCode        string    `json:"shortCode"`
	Tags             []string  `json:"tags"`
}

func (r *GroupSearch) fix() {
	r.Description = fixChars(r.Description)
	r.Name = fixChars(r.Name)
	r.Rules = fixChars(r.Rules)
}

type GroupCalendarResponse struct {
	HasNext    bool             `json:"hasNext"`
	Results    []*GroupCalendar `json:"results"`
	TotalCount int              `json:"totalCount"`
}

func (r *GroupCalendarResponse) fix() {
	for i := range r.Results {
		r.Results[i].fix()
	}
}

type GroupCalendar struct {
	ID                           string                `json:"id"`
	AccessType                   string                `json:"accessType"`
	Category                     GroupCalendarCategory `json:"category"`
	CloseInstanceAfterEndMinutes int                   `json:"closeInstanceAfterEndMinutes"`
	CreatedAt                    time.Time             `json:"createdAt"`
	DeletedAt                    *time.Time            `json:"deletedAt"`
	Description                  string                `json:"description"`
	EndsAt                       time.Time             `json:"endsAt"`
	Featured                     bool                  `json:"featured"`
	GuestEarlyJoinMinutes        int                   `json:"guestEarlyJoinMinutes"`
	HostEarlyJoinMinutes         int                   `json:"hostEarlyJoinMinutes"`
	ImageID                      string                `json:"imageID"`
	ImageURL                     string                `json:"imageURL"`
	InterestedUserCount          int                   `json:"interestedUserCount"`
	IsDraft                      bool                  `json:"isDraft"`
	Languages                    []Language            `json:"languages"`
	OwnerID                      string                `json:"ownerId"`
	Platforms                    []Platform            `json:"platforms"`
	RoleIDs                      []string              `json:"roleIds"`
	StartsAt                     time.Time             `json:"startsAt"`
	Tags                         []string              `json:"tags"`
	Title                        string                `json:"title"`
	Type                         string                `json:"type"`
	UpdatedAt                    time.Time             `json:"updatedAt"`
	UsesInstanceOverflow         bool                  `json:"usesInstanceOverflow"`
}

func (r *GroupCalendar) fix() {
	r.Description = fixChars(r.Description)
	r.Title = fixChars(r.Title)
	for i := range r.Tags {
		r.Tags[i] = fixChars(r.Tags[i])
	}
}

type GroupPostsResponse struct {
	Posts []GroupPost `json:"posts"`
	Total int         `json:"total"`
}

func (r *GroupPostsResponse) fix() {
	for i := range r.Posts {
		r.Posts[i].fix()
	}
}

type GroupPost struct {
	AuthorID   string    `json:"authorId"`
	CreatedAt  time.Time `json:"createdAt"`
	EditorID   string    `json:"editorId"`
	GroupID    string    `json:"groupId"`
	ID         string    `json:"id"`
	ImageID    string    `json:"imageId"`
	ImageURL   string    `json:"imageUrl"`
	RoleIDs    []string  `json:"roleIds"`
	Text       string    `json:"text"`
	Title      string    `json:"title"`
	UpdatedAt  time.Time `json:"updatedAt"`
	Visibility string    `json:"visibility"`
}

func (r *GroupPost) fix() {
	r.Text = fixChars(r.Text)
	r.Title = fixChars(r.Title)
}

// NotificationType enum.
// ENUM(
// economy.alert // Economy
// group.announcement // Group Announcement
// group.informative // Group
// group.invite // Group Invite
// group.joinRequest // Group Join Request
// group.post // Group Post
// event.announcement // Event Announcement
// invite.instance.contentGated // Content Gated
// moderation.contentRestriction // Content Moderation
// moderation.notice // Moderation Notice
// moderation.warning.group // Group Moderation Warning
// moderation.report.closed // Moderation
// avatarReview.success // Avatar Approved
// avatarReview.failure // Avatar Rejected
// promo.redeem // Promo
// badge.earned // Badge Earned
// text.adventure // Adventure
// vrcplus.gift // VRC+ Gift
// boop // Boop
// ).
type NotificationType string

func (n NotificationType) FullName() string {
	v := map[NotificationType]string{
		NotificationTypeEconomyAlert:                 "Economy",
		NotificationTypeGroupAnnouncement:            "Group Announcement",
		NotificationTypeGroupInformative:             "Group",
		NotificationTypeGroupInvite:                  "Group Invite",
		NotificationTypeGroupJoinRequest:             "Group Join Request",
		NotificationTypeGroupPost:                    "Group Post",
		NotificationTypeEventAnnouncement:            "Event Announcement",
		NotificationTypeInviteInstanceContentGated:   "Content Gated",
		NotificationTypeModerationContentRestriction: "Content Moderation",
		NotificationTypeModerationNotice:             "Moderation Notice",
		NotificationTypeModerationWarningGroup:       "Group Moderation Warning",
		NotificationTypeModerationReportClosed:       "Moderation",
		NotificationTypeAvatarReviewSuccess:          "Avatar Approved",
		NotificationTypeAvatarReviewFailure:          "Avatar Rejected",
		NotificationTypePromoRedeem:                  "Promo",
		NotificationTypeBadgeEarned:                  "Badge Earned",
		NotificationTypeTextAdventure:                "Adventure",
		NotificationTypeVrcplusGift:                  "VRC+ Gift",
		NotificationTypeBoop:                         "Boop",
	}
	name, ok := v[n]
	if !ok {
		return string(n)
	}
	return name
}

type NotificationResponse struct {
	Data    string `json:"data"`
	Icon    string `json:"icon"`
	Text    string `json:"text"`
	TextKey string `json:"textKey"`
	Type    string `json:"type"`
}

type Notifications []*Notification

func (n Notifications) fix() {
	for i := range n {
		n[i].fix()
	}
}

type Notification struct {
	CanDelete              bool                    `json:"canDelete"`
	Category               string                  `json:"category"`
	CreatedAt              time.Time               `json:"createdAt"`
	Data                   NotificationData        `json:"data"`
	ExpiresAt              time.Time               `json:"expiresAt"`
	ExpiryAfterSeen        int                     `json:"expiryAfterSeen"`
	ID                     string                  `json:"id"`
	IgnoreDND              bool                    `json:"ignoreDND"`
	ImageURL               string                  `json:"imageUrl"`
	IsSystem               bool                    `json:"isSystem"`
	Link                   string                  `json:"link"`
	LinkText               string                  `json:"linkText"`
	LinkTextKey            string                  `json:"linkTextKey"`
	Message                string                  `json:"message"`
	MessageKey             string                  `json:"messageKey"`
	ReceiverUserID         string                  `json:"receiverUserId"`
	RelatedNotificationsID string                  `json:"relatedNotificationsId"`
	RequireSeen            bool                    `json:"requireSeen"`
	Responses              []*NotificationResponse `json:"responses"`
	Seen                   bool                    `json:"seen"`
	SenderUserID           string                  `json:"senderUserId"`
	SenderUsername         string                  `json:"senderUsername"`
	Title                  string                  `json:"title"`
	TitleKey               string                  `json:"titleKey"`
	Type                   NotificationType        `json:"type"`
	UpdatedAt              time.Time               `json:"updatedAt"`
	Version                int                     `json:"version"`
}

func (n *Notification) fix() {
	n.Data.fix()

	n.LinkText = fixChars(n.LinkText)
	n.Message = fixChars(n.Message)
	n.Title = fixChars(n.Title)
}

type NotificationData struct {
	AnnouncementTitle string `json:"announcementTitle"`
	GroupID           string `json:"groupId"`
	GroupName         string `json:"groupName"`
}

func (n *NotificationData) fix() {
	n.AnnouncementTitle = fixChars(n.AnnouncementTitle)
	n.GroupName = fixChars(n.GroupName)
}

func GroupURL(id string) string {
	return "https://vrchat.com/home/group/" + id
}

func fixChars(s string) string {
	replaces := map[string]string{
		`ǃ`: `!`,
		`＠`: `@`,
		`＃`: `#`,
		`＄`: `$`,
		`％`: `%`,
		`＾`: `^`,
		`＆`: `&`,
		`∗`: `*`,
		`（`: `(`,
		`）`: `)`,
		`_`: `_`,
		`＋`: `+`,
		`＝`: `=`,
		`｛`: `{`,
		`｝`: `}`,
		`［`: `[`,
		`］`: `]`,
		`;`: `;`,
		`˸`: `:`,
		`＂`: `"`,
		`＼`: `\`,
		`｜`: `|`,
		`⁄`: `/`,
		`․`: `.`,
		`‚`: `,`,
	}

	for k, v := range replaces {
		s = strings.ReplaceAll(s, k, v)
	}

	return s
}
