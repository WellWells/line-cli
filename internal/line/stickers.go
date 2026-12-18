package line

import (
	"strings"

	"github.com/ncruces/go-sqlite3"
)

type StickerPackage struct {
	PackageID string `json:"package_id"`
	Name      string `json:"name,omitempty"`
	Author    string `json:"author,omitempty"`
	installed int64
}

func (r *Reader) Stickers(query string) ([]StickerPackage, error) {
	var packs []StickerPackage
	var err error
	if r.db.IsNative() {
		packs, err = r.onlineStickers()
	} else {
		err = r.scanOpt("SELECT _id,_name,_author FROM _stickerProductNew WHERE _owned=1 ORDER BY _installedTime DESC", func(st *sqlite3.Stmt) {
			packs = append(packs, StickerPackage{PackageID: st.ColumnText(0), Name: st.ColumnText(1), Author: st.ColumnText(2)})
		})
	}
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	out := packs[:0]
	for _, p := range packs {
		if strings.Contains(p.PackageID, q) || strings.Contains(strings.ToLower(p.Name), q) || strings.Contains(strings.ToLower(p.Author), q) {
			out = append(out, p)
		}
	}
	return out, nil
}

func CheckSticker(pair string) error {
	pkg, id, _ := strings.Cut(pair, "/")
	for _, s := range []string{pkg, id} {
		if s == "" || strings.Trim(s, "0123456789") != "" || s[0] == '0' {
			return &Error{Code: ErrInvalidArgument, Message: "--sticker requires PACKAGE/STICKER (two positive decimal ids)"}
		}
	}
	return nil
}
