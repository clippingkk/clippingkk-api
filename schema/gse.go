package schema

import (
	"github.com/go-ego/gse"
	"github.com/go-ego/gse/hmm/pos"
)

var (
	seg    gse.Segmenter
	posSeg pos.Segmenter
)

func init() {
	// 加载默认词典
	seg.LoadDict()
	seg.LoadDictEmbed()
	// 加载简体中文词典
	seg.LoadDict("zh_s")
	seg.LoadDictEmbed("zh_s")
	// 加载繁体中文词典
	// seg.LoadDict("zh_t")
	// 加载日文词典
	// seg.LoadDict("jp")
}
