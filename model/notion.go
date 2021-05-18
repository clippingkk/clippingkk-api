package model

import (
	"context"
	"fmt"
	"time"

	"github.com/sorcererxw/go-notion"
)

type NotionService interface {
}

type notionService struct {
	notionAPI notion.API
}

func NewNotionService() NotionService {
	notionAPI := notion.NewClient(notion.Settings{
		Token: "",
	})
	return notionService{
		notionAPI: notionAPI,
	}
}

func (n notionService) Write(dbID string, clippings []Clipping) error {
	ctx := context.Background()

	clippingsGrouped := make(map[string][]Clipping, 0)

	for _, c := range clippings {
		_, ok := clippingsGrouped[c.Title]
		if ok {
			clippingsGrouped[c.Title] = append(clippingsGrouped[c.Title], c)
		} else {
			clippingsGrouped[c.Title] = []Clipping{c}
		}
	}

	for k, g := range clippingsGrouped {
		property := map[string]*notion.DatabaseProperty{
			k: {
				Type: notion.PropertyTitle,
			},
			time.Now().Format(time.RFC3339): {
				Type: notion.PropertyCreatedTime,
			},
		}
		var blocks []*notion.Block

		// group by clippings
		for _, c := range g {
			blocks = append(blocks, &notion.Block{
				Object: notion.ObjectBlock,
				Type:   notion.BlockParagraph,
				Paragraph: &notion.Paragraph{
					Text: []*notion.RichText{
						{
							Type: notion.RichTextText,
							Text: &notion.Text{
								Content: c.Content,
								Link: &notion.Link{
									URL: fmt.Sprintf("https://clippingkk.annatarhe.com/dash/%d/clippings/%d", c.CreatedBy, c.ID),
								},
							},
						},
						{
							Type: notion.RichTextText,
							Text: &notion.Text{
								Content: "摘录于： " + c.CreatedAt.Format(time.RFC3339),
							},
						},
						{
							Type: notion.RichTextText,
							Text: &notion.Text{
								Content: "",
							},
						},
					},
				},
			})
		}
		_, err := n.notionAPI.CreatePage(ctx, notion.Parent{
			Type:       notion.ParentDatabase,
			DatabaseID: dbID,
		}, property, blocks...)
		if err != nil {
			return err
		}

		// 避免 429
		time.Sleep(time.Second * 10)
	}

	return nil
}
