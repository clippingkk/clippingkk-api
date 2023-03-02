package schema

import (
	"embed"
	"os"

	"github.com/clippingkk/clippingkk-api/config"
	"github.com/clippingkk/clippingkk-api/db"
	"github.com/clippingkk/clippingkk-api/model"
	"github.com/pemistahl/lingua-go"
	"github.com/sirupsen/logrus"
)

type QueryResolver struct{}

var userService model.UserService
var mailService model.MailService
var clippingsService model.ClippingService
var wechatService model.WechatService
var commentService model.CommentService
var imageService model.ImageService
var lcServcie model.LeancloudService
var web3Service model.Web3Service
var gitCommit string
var moralisService model.MoralisApi
var cfTurnstile model.CfTurnstileService
var stripeService model.StripeService
var openAIService model.OpenAIService
var wenquService model.WenquService
var langDetector lingua.LanguageDetector

var appleService model.AppleService

type queryResolverPayload struct {
	Offset *int32
}

//go:embed schema.graphql types/*.graphql
var graphqlSchema embed.FS

var fileNames = []string{
	"schema.graphql",
	"types/admin.graphql",
	"types/books.graphql",
	"types/clippings.graphql",
	"types/comments.graphql",
	"types/public.graphql",
	"types/reaction.graphql",
	"types/user.graphql",
	"types/webhook.graphql",
}

func String() string {
	files := make([]byte, 0)

	for _, fn := range fileNames {
		b, err := graphqlSchema.ReadFile(fn)
		if err != nil {
			logrus.Panicln(err)
		}
		files = append(files, b...)
	}

	return string(files)
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func InitService(
	commitID string,
) {
	gitCommit = commitID
	userService = model.NewUserService(db.DB)
	mailService = model.NewMailService()
	clippingsService = model.NewClippingService()
	wechatService = model.NewWechatService()
	commentService = model.NewCommentService()
	imageService = model.NewImageService()
	cfTurnstile = model.NewCfTurnstileService(config.GetRuntimeConfig().CfTurnstileSecret)
	moralisService = model.NewMoralisAPI("https://deep-index.moralis.io", config.GetRuntimeConfig().MoralisKey)
	appleService = model.NewAppleService(config.AppleAuthP8Secret)
	lcServcie = model.NewLeancloudService(
		model.LeancloudHost,
		"1.1",
		getEnv("LC_APP_ID", config.GetRuntimeConfig().LCAppID),
		getEnv("LC_APP_KEY", config.GetRuntimeConfig().LCAppKey),
	)
	w3s, err := model.NewWeb3Service(
		getEnv("ETH_GATEWAY", ""),
	)
	if err != nil {
		logrus.Panicln(err)
	}
	web3Service = w3s
	languages := []lingua.Language{
		lingua.English,
		lingua.Chinese,
	}

	langDetector = lingua.NewLanguageDetectorBuilder().
		FromLanguages(languages...).
		WithMinimumRelativeDistance(0.9).
		Build()
}

func InjectService(
	oai model.OpenAIService,
	wq model.WenquService,
) {
	openAIService = oai
	wenquService = wq
}
