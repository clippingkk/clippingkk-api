package model

import (
	"context"
	"fmt"
	"time"

	"github.com/dstotijn/go-notion"
)

type NotionService interface {
	Write(pageID string, clippings []Clipping) error
}

type notionService struct {
	notionAPI *notion.Client
}

func NewNotionService(token string) NotionService {
	notionAPI := notion.NewClient(token)
	return notionService{
		notionAPI: notionAPI,
	}
}

func (n notionService) Write(pageID string, clippings []Clipping) error {
	ctx := context.Background()

	clippingsGrouped := make(map[string][]Clipping)

	for _, c := range clippings {
		_, ok := clippingsGrouped[c.Title]
		if ok {
			clippingsGrouped[c.Title] = append(clippingsGrouped[c.Title], c)
		} else {
			clippingsGrouped[c.Title] = []Clipping{c}
		}
	}

	for k, g := range clippingsGrouped {
		var blocks []notion.Block

		// group by clippings
		for _, c := range g {
			blocks = append(
				blocks,
				notion.Block{
					Type: notion.BlockTypeParagraph,
					Paragraph: &notion.RichTextBlock{
						Text: []notion.RichText{
							{
								Text: &notion.Text{
									Content: c.Content + "\n",
								},
							},
						},
					},
				},
				notion.Block{
					Type: notion.BlockTypeParagraph,
					Paragraph: &notion.RichTextBlock{
						Text: []notion.RichText{
							{
								Text: &notion.Text{
									Content: "摘录于： " + c.CreatedAt.Format(time.RFC3339),
									Link: &notion.Link{
										URL: fmt.Sprintf("https://clippingkk.annatarhe.com/dash/%d/clippings/%d", c.CreatedBy, c.ID),
									},
								},
							},
						},
					},
				},
				notion.Block{
					Type: notion.BlockTypeParagraph,
					Paragraph: &notion.RichTextBlock{
						Text: []notion.RichText{
							{
								Text: &notion.Text{
									Content: "\n",
								},
							},
						},
					},
				},
			)
		}
		_, err := n.notionAPI.CreatePage(ctx, notion.CreatePageParams{
			ParentType: notion.ParentTypePage,
			ParentID:   pageID,
			Title: []notion.RichText{
				{
					Text: &notion.Text{Content: k},
				},
			},
			Children: blocks,
		})
		if err != nil {
			return err
		}

		// 避免 429
		time.Sleep(time.Second * 10)
	}

	return nil
}
