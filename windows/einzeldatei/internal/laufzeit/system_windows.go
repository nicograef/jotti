package laufzeit

import (
	"context"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"unsafe"

	"golang.org/x/sys/windows"
)

// herausgeber steht im Zertifikat des Pakets als Organisation (O) und als Name (CN).
const herausgeber = "Microsoft Corporation"

var (
	wintrust                   = windows.NewLazySystemDLL("wintrust.dll")
	procProvDataFromStateData  = wintrust.NewProc("WTHelperProvDataFromStateData")
	procGetProvSignerFromChain = wintrust.NewProc("WTHelperGetProvSignerFromChain")
	procGetProvCertFromChain   = wintrust.NewProc("WTHelperGetProvCertFromChain")
	errKeinUnterzeichner       = errors.New("die Signatur nennt keinen Unterzeichner")
)

// cryptProviderCert ist der Anfang von CRYPT_PROVIDER_CERT aus wintrust.h.
type cryptProviderCert struct {
	_    uint32 // cbStruct
	cert *windows.CertContext
}

func system32() (string, error) {
	return windows.GetSystemDirectory()
}

func sperren(path string) (freigeben func(), err error) {
	return Sperren(path, herausgeber)
}

// Sperren öffnet path ohne Freigabe zum Schreiben, Löschen und Umbenennen und prüft die
// Signatur von herausgeber über dieses Handle. Bis freigeben kann niemand die geprüfte Datei austauschen.
func Sperren(path, herausgeber string) (freigeben func(), err error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	datei, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil,
		windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	if err := pruefeSignatur(name, datei, herausgeber); err != nil {
		_ = windows.CloseHandle(datei)
		return nil, fmt.Errorf("%w: %w", errSignatur, err)
	}
	return func() { _ = windows.CloseHandle(datei) }, nil
}

// pruefeSignatur verlangt eine gültige eingebettete Authenticode-Signatur von herausgeber.
// Sperrlisten bleiben ungeprüft: Der Weg per USB-Stick muss ohne Internet gelingen.
func pruefeSignatur(name *uint16, datei windows.Handle, herausgeber string) error {
	data := &windows.WinTrustData{
		Size:             uint32(unsafe.Sizeof(windows.WinTrustData{})),
		UIChoice:         windows.WTD_UI_NONE,
		RevocationChecks: windows.WTD_REVOKE_NONE,
		UnionChoice:      windows.WTD_CHOICE_FILE,
		StateAction:      windows.WTD_STATEACTION_VERIFY,
		ProvFlags:        windows.WTD_DISABLE_MD2_MD4,
		FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(&windows.WinTrustFileInfo{
			Size:     uint32(unsafe.Sizeof(windows.WinTrustFileInfo{})),
			FilePath: name,
			File:     datei,
		}),
	}
	err := windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, data)
	defer func() {
		data.StateAction = windows.WTD_STATEACTION_CLOSE
		_ = windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, data)
	}()
	if err != nil {
		return err
	}
	subject, err := unterzeichner(data.StateData)
	if err != nil {
		return err
	}
	if subject.CommonName != herausgeber || !slices.Equal(subject.Organization, []string{herausgeber}) {
		return fmt.Errorf("unterzeichnet von %q statt von %q", subject.String(), herausgeber)
	}
	return nil
}

// unterzeichner liest den Inhaber aus dem Zertifikat, das WinVerifyTrust geprüft hat.
func unterzeichner(state windows.Handle) (pkix.Name, error) {
	prov, _, _ := procProvDataFromStateData.Call(uintptr(state))
	if prov == 0 {
		return pkix.Name{}, errKeinUnterzeichner
	}
	signer, _, _ := procGetProvSignerFromChain.Call(prov, 0, 0, 0)
	if signer == 0 {
		return pkix.Name{}, errKeinUnterzeichner
	}
	r, _, _ := procGetProvCertFromChain.Call(signer, 0)
	if r == 0 {
		return pkix.Name{}, errKeinUnterzeichner
	}
	// Der Speicher gehört wintrust.dll und lebt bis WTD_STATEACTION_CLOSE.
	provCert := *(**cryptProviderCert)(unsafe.Pointer(&r))
	if provCert.cert == nil {
		return pkix.Name{}, errKeinUnterzeichner
	}
	cert, err := x509.ParseCertificate(unsafe.Slice(provCert.cert.EncodedCert, provCert.cert.Length))
	if err != nil {
		return pkix.Name{}, err
	}
	return cert.Subject, nil
}

func ausfuehren(ctx context.Context, path string, args ...string) (int, error) {
	err := exec.CommandContext(ctx, path, args...).Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	return 0, err
}
