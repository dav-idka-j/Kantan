package sources

type Gelbooru struct {
	apiKey                string
	userId                string
	updateIntervalMinutes int
	fetchLimit            int // Number of posts to fetch from Gelbooru
}

func NewGelbooru(
	apiKey string,
	userId string,
	fetchLimit int,
	updateIntervalMinutes int,
) *Gelbooru {
	return &Gelbooru{
		apiKey:                apiKey,
		userId:                userId,
		fetchLimit:            fetchLimit,
		updateIntervalMinutes: updateIntervalMinutes,
	}
}
