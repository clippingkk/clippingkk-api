package model

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/dstotijn/go-notion"
	"github.com/sirupsen/logrus"
)

type NotionService interface {
	Write(pageID string, clippings []Clipping) error
	Export(ctx context.Context, pageID string, books []WenquBook, clippings []Clipping) error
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

func (n notionService) generateClippingBlock(c Clipping) []notion.Block {
	return []notion.Block{
		notion.ParagraphBlock{
			RichText: []notion.RichText{
				{
					Text: &notion.Text{
						Content: c.Content,
					},
				},
			},
		},
		notion.ParagraphBlock{
			RichText: []notion.RichText{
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
		notion.DividerBlock{},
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
				n.generateClippingBlock(c)...,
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

// Export 导出 clippings 到 notion 页面
// 1. clippings 和 books 转换为 map 结构
// 2. 用开始的 100 个 clippings 生成 blocks 然后写入页面
// 3. 如果有剩余，追加到页面中
func (n notionService) Export(ctx context.Context, pageID string, books []WenquBook, clippings []Clipping) error {
	bookClippings := make(map[int][]Clipping)
	for _, c := range clippings {
		bookId, err := strconv.Atoi(c.BookID)
		if err != nil {
			logrus.Errorln(err)
			continue
		}
		_, ok := bookClippings[bookId]
		if ok {
			bookClippings[bookId] = append(bookClippings[bookId], c)
		} else {
			bookClippings[bookId] = []Clipping{c}
		}
	}

	bookMap := make(map[int]WenquBook)
	for _, b := range books {
		bookMap[b.DoubanID] = b
	}

	for k, g := range bookClippings {
		b := bookMap[k]
		var blocks []notion.Block

		// 先给书的简介
		blocks = append(
			blocks,
			notion.ParagraphBlock{
				RichText: []notion.RichText{
					{
						Text: &notion.Text{
							Content: b.Summary,
						},
					},
				},
			},
		)

		// 作者简介
		if len(b.AuthorIntro) > 0 {
			blocks = append(blocks, notion.ParagraphBlock{
				RichText: []notion.RichText{
					{
						Text: &notion.Text{
							Content: "作者： " + b.Author + ". " + b.AuthorIntro,
						},
					},
				},
			})
		}

		blocks = append(
			blocks,
			notion.DividerBlock{},
		)

		for _, c := range g {
			blocks = append(
				blocks,
				n.generateClippingBlock(c)...,
			)
		}

		// 分批调用， notion api 最多只支持 100 个 block
		firstBlocks := make([]notion.Block, 0)
		rests := make([]notion.Block, 0)

		if len(blocks) > 100 {
			firstBlocks = blocks[:100]
			rests = blocks[100:]
		} else {
			firstBlocks = blocks
		}

		coverInfo := &notion.Cover{
			Type: notion.FileTypeExternal,
			External: &notion.FileExternal{
				URL: b.Image,
			},
		}

		if len(b.Image) <= 0 {
			coverInfo = nil
		}

		page, err := n.notionAPI.CreatePage(ctx, notion.CreatePageParams{
			ParentType: notion.ParentTypePage,
			ParentID:   pageID,
			Cover:      coverInfo,
			Title: []notion.RichText{
				{
					Text: &notion.Text{Content: b.Title},
				},
			},
			Children: firstBlocks,
		})

		if err != nil {
			return err
		}

		if len(rests) <= 0 {
			continue
		}

		savedCount := 0
		for savedCount < len(rests) {
			_, err := n.notionAPI.AppendBlockChildren(ctx, page.ID, rests[savedCount:savedCount+100])
			if err != nil {
				return err
			}
			savedCount += 100
		}
	}

	return nil
}
