package line

import "testing"

func featureReader(t *testing.T) *Reader {
	t.Helper()
	db, err := OpenSynthetic(`
 INSERT INTO _profile(_mid,_displayName) VALUES('u0','Me');
 INSERT INTO _chat(_id,_unreadCount,_announcement) VALUES ('u1',2,'[{"announcementSeq":"1","createdTime":1700000000000,"creatorMid":"u1","contents":{"text":"hi","link":"line://nv/chatMsg?messageId=101&chatId=u1"}},{"announcementSeq":2,"type":2,"createdTime":"1700000000001","contents":{"text":false,"link":"https://example.org"}}]'),('m1',1,NULL),('c1',0,'oops'),('t1',1,'');
 INSERT INTO _squareChat(_squareChatMid,_name,_announcement) VALUES('m1','Open','[{"announcementSeq":7,"creator":"p1","createdAt":"1700000000002","contents":{"textMessageAnnouncementContents":{"messageId":"30","text":"square"}}}]');
 INSERT INTO _squareThread(_threadMid,_chatMid,_unreadCount) VALUES('t1','m1',1);
 INSERT INTO _contact(_mid,_displayName,_displayNameOverridden,_status,_favoriteTime,_settings) VALUES ('u1','Bo','B',1,10,4),('u2','C','',1,0,0),('u3','D','',1,0,0),('u4','D','',0,0,0);
 INSERT INTO _groupChat(_chatMid,_chatName,_extra) VALUES('c1','Team','{"groupExtra":{"memberMids":{"u1":1},"inviteeMids":{"u2":2}}}');
 INSERT INTO _message(_chatId,_id,_from,_text,_createdTime,_attribute,_contentType) VALUES('u1','101','u1','hi',1,0,0),('u1','102','u0','ok',2,0,0),('u1','100','u1','gone',0,1,0),('t1','80','p1','hey',3,0,0),('u1','99','u1',NULL,0,0,1);
 CREATE TABLE _stickerProductNew (_id TEXT,_name TEXT,_author TEXT,_version INTEGER,_owned INTEGER,_installedTime INTEGER);
 INSERT INTO _stickerProductNew VALUES('3','Bear','A',2,1,1),('4','Fox','B',3,1,2),('5','Other','B',1,0,3);`)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return NewReader(db)
}

func TestStoredAnnouncements(t *testing.T) {
	r := featureReader(t)
	a, err := r.Announcements("B")
	if err != nil || len(a) != 2 || a[0].URL != "https://example.org" || a[0].Text != "" || a[1].ID != "1" || a[1].MessageID != "101" || a[1].URL != "" || a[1].CreatedBy != "B" {
		t.Fatal("bad talk announcements")
	}
	a, err = r.Announcements("m1")
	if err != nil || len(a) != 1 || a[0].Text != "square" || a[0].MessageID != "30" || a[0].CreatedByID != "p1" || a[0].CreatedAt == "" {
		t.Fatal("bad open announcement")
	}
	if a, err = r.Announcements("c1"); err != nil || len(a) != 0 {
		t.Fatal("bad JSON")
	}
	if err := r.db.conn.Exec("DROP TABLE _chat"); err != nil {
		t.Fatal(err)
	}
	if a, err = r.Announcements("u1"); err != nil || len(a) != 0 {
		t.Fatal("missing announcement table")
	}
}
func TestOwnedStickers(t *testing.T) {
	r := featureReader(t)
	for q, want := range map[string]string{"": "43", "bear": "3", "b": "43", "4": "4", "5": ""} {
		a, err := r.Stickers(q)
		got := ""
		for _, p := range a {
			got += p.PackageID
		}
		if err != nil || got != want {
			t.Fatal("wrong packages")
		}
	}
	if err := r.db.conn.Exec("DROP TABLE _stickerProductNew"); err != nil {
		t.Fatal(err)
	}
	if a, err := r.Stickers(""); err != nil || len(a) != 0 {
		t.Fatal("missing table")
	}
}
