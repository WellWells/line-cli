package cli

import (
	"fmt"

	"github.com/WellWells/line-cli/internal/line"
)

func init() {
	commands["announcements"] = (*runCtx).announcements
	commands["stickers"] = (*runCtx).stickers
	formatSpecs["announcements"] = formatSpec{text: true}
	formatSpecs["stickers"] = formatSpec{text: true}
	buildDocs["members"] = chatListDocs
	buildHuman["members"] = chatListHuman
}

func (rc *runCtx) announcements(args []string) int {
	fs := newFlags("announcements")
	w := newConfirmation(fs)
	w.to = fs.String("to", "", "")
	id := fs.String("id", "", "")
	if err := parseArgs(fs, args, strictBools...); err != nil {
		return rc.fail(err)
	}
	sub, chat := timelineSub(fs.Args(), []string{"add", "remove"})
	if sub == "" {
		if err := onlyFlags(fs, "announcements <chat>"); err != nil {
			return rc.fail(err)
		}
		if chat == "" {
			return rc.fail(invalid("announcements requires a chat id or name"))
		}
		var rows []line.Announcement
		err := rc.withReader(func(r *line.Reader) (e error) { rows, e = r.Announcements(chat); return })
		if err != nil {
			return rc.fail(err)
		}
		if !rc.text {
			return rc.emit(list(rows))
		}
		for _, a := range rows {
			fmt.Fprintln(rc.out, cols(a.CreatedAt, a.ID, a.CreatedBy, a.CreatedByID, a.MessageID, a.Text, a.URL))
		}
		return 0
	}
	if err := w.start("announcements "+sub, chat); err != nil {
		return rc.fail(err)
	}
	if err := line.CheckMessageID("--id", *id); err != nil {
		return rc.fail(err)
	}
	if err := w.confirm(sub + " an announcement"); err != nil {
		return rc.fail(err)
	}
	rc.offline = *w.dry
	var p *line.AnnouncementPlan
	err := rc.withReader(func(r *line.Reader) (e error) {
		p, e = r.ChangeAnnouncement(sub, *w.to, *id, *w.dry, rc.notify)
		return
	})
	if err != nil {
		return rc.fail(err)
	}
	if !rc.text {
		return rc.emit(p)
	}
	rc.textf("%s %s (%s)\nannouncement: %s\nmessage: %s\n%s %s\ndry_run=%t sent=%t verified=%t\n", p.Action, p.ToName, p.To, p.ID, p.MessageID, p.Text, p.URL, p.DryRun, p.Sent, p.Verified)
	return 0
}

func (rc *runCtx) stickers(args []string) int {
	fs := newFlags("stickers")
	if err := parseArgs(fs, args); err != nil {
		return rc.fail(err)
	}
	var packs []line.StickerPackage
	err := rc.withReader(func(r *line.Reader) (e error) { packs, e = r.Stickers(positional(fs)); return })
	if err != nil {
		return rc.fail(err)
	}
	if !rc.text {
		return rc.emit(list(packs))
	}
	for _, p := range packs {
		fmt.Fprintln(rc.out, cols(p.PackageID, p.Name, p.Author))
	}
	return 0
}
