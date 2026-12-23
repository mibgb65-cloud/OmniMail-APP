package services

import (
	"io"
	"os"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"

	"omnimail/internal/apperr"
	"omnimail/internal/contacts"
	"omnimail/internal/contacts/enterprise"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

type ContactService struct {
	auto         contactAutoSync
	backupMu     sync.Mutex
	tokenMgr     *oauth.TokenManager
	directory    directorySync
	mgr          *profilemgr.Manager
	app          *application.App
	win          *application.WebviewWindow
	exportTarget func(defaultName string) (string, error)
}

func NewContactService(mgr *profilemgr.Manager) *ContactService {
	return &ContactService{
		mgr: mgr, tokenMgr: oauth.NewTokenManager(),
		directory: directorySync{fetch: enterprise.FetchEADirectory, jobs: make(map[directoryKey]*directoryJob)},
	}
}

func AttachContactRuntime(s *ContactService, app *application.App, win *application.WebviewWindow) {
	if s == nil {
		return
	}
	s.app = app
	s.win = win
}

func (s *ContactService) ListContacts(query contacts.ContactQuery) ([]contacts.ContactItemDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	if query == (contacts.ContactQuery{}) {
		return contacts.Directory(sess.DB)
	}
	return contacts.ListContacts(sess.DB, query)
}

func (s *ContactService) SaveContact(item contacts.ContactItemDTO) (contacts.ContactItemDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return contacts.ContactItemDTO{}, err
	}
	return contacts.SaveContact(sess.DB, item)
}

func (s *ContactService) DeleteContact(id string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	return contacts.DeleteContact(sess.DB, id)
}

func (s *ContactService) SuggestRecipients(prefix string) ([]contacts.ContactItemDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return contacts.SuggestRecipients(sess.DB, prefix)
}

func (s *ContactService) ImportVCard() (contacts.VCardImportResult, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return contacts.VCardImportResult{}, err
	}
	return s.importContacts(sess.Meta.ID, "")
}

func (s *ContactService) ImportVCardToGroup(profileID, group string) (contacts.VCardImportResult, error) {
	if _, err := s.requireContactProfile(profileID); err != nil {
		return contacts.VCardImportResult{}, err
	}
	return s.importContacts(profileID, group)
}

func (s *ContactService) importContacts(profileID, group string) (contacts.VCardImportResult, error) {
	if s.app == nil {
		return contacts.VCardImportResult{}, nil
	}
	dlg := s.app.Dialog.OpenFile().
		SetTitle("选择 vCard 联系人文件 (.vcf)").
		CanChooseFiles(true).
		AddFilter("vCard 文件", "*.vcf;*.vcard")
	if s.win != nil {
		dlg.AttachToWindow(s.win)
	}
	chosen, dErr := dlg.PromptForSingleSelection()
	if dErr != nil {
		return contacts.VCardImportResult{}, dErr
	}
	if chosen == "" {
		return contacts.VCardImportResult{}, nil
	}
	raw, rErr := readVCardFile(chosen)
	if rErr != nil {
		return contacts.VCardImportResult{}, rErr
	}
	sess, err := s.requireContactProfile(profileID)
	if err != nil {
		return contacts.VCardImportResult{}, err
	}
	var defAccID string
	_ = sess.DB.QueryRow(`SELECT id FROM accounts ORDER BY is_default DESC, created_at ASC LIMIT 1`).Scan(&defAccID)
	res, iErr := contacts.ImportVCardIntoGroup(sess.DB, defAccID, string(raw), group)
	res.FilePath = chosen
	return res, iErr
}

func readVCardFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, contacts.MaxVCardImportBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > contacts.MaxVCardImportBytes {
		return nil, apperr.New(apperr.CodeInvalidInput, "vCard 文件过大，请拆分后导入")
	}
	return raw, nil
}

func (s *ContactService) ListBlacklist() ([]contacts.BlacklistEntryDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return contacts.ListBlacklist(sess.DB)
}

func (s *ContactService) AddBlacklist(target, kind, reason string) (contacts.BlacklistEntryDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return contacts.BlacklistEntryDTO{}, err
	}
	return contacts.AddBlacklist(sess.DB, target, kind, reason)
}

func (s *ContactService) RemoveBlacklist(id string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	return contacts.RemoveBlacklist(sess.DB, id)
}
