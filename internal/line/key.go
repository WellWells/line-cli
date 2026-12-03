package line

func readFirstPage(mainEdb string) ([]byte, int, error) {
	f, err := openShared(mainEdb)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	ps, err := readPageSize(f)
	if err != nil {
		return nil, 0, err
	}
	page1 := make([]byte, ps)
	if _, err := f.ReadAt(page1, 0); err != nil {
		return nil, 0, &Error{Code: ErrDBAccess, Message: "cannot read first page"}
	}
	return page1, ps, nil
}

func verifyPassphrase(page1 []byte, passphrase []byte) (key, bool) {
	m := deriveKey(passphrase)
	buf := append([]byte(nil), page1...)
	if decryptPage1(buf, m) {
		return m, true
	}
	return key{}, false
}

func Init(notify func(string)) error {
	return SelectProvider().Init(notify)
}
