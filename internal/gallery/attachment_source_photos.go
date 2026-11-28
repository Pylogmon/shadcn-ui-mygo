package gallery

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed attachment-assets/workspace.jpg
var attachmentWorkspaceJPEG []byte

//go:embed attachment-assets/desk.jpg
var attachmentDeskJPEG []byte

//go:embed attachment-assets/office.jpg
var attachmentOfficeJPEG []byte

//go:embed attachment-assets/patio.jpg
var attachmentPatioJPEG []byte

//go:embed attachment-assets/exterior.jpg
var attachmentExteriorJPEG []byte

type attachmentSourcePhoto struct {
	name, meta, alt, url string
	bitmap               func() *ui.Bitmap
}

func newAttachmentSourcePhoto(data []byte, id, name, meta, alt string) attachmentSourcePhoto {
	return attachmentSourcePhoto{name: name, meta: meta, alt: alt,
		url:    "https://images.unsplash.com/photo-" + id + "?w=900&auto=format&fit=crop&q=80",
		bitmap: sync.OnceValue(func() *ui.Bitmap { return cardDecodeBitmap(data) }),
	}
}

var attachmentSourcePhotos = [...]attachmentSourcePhoto{
	newAttachmentSourcePhoto(attachmentWorkspaceJPEG, "1497366754035-f200968a6e72", "workspace.png", "PNG · 820 KB", "Workspace"),
	newAttachmentSourcePhoto(attachmentDeskJPEG, "1497215728101-856f4ea42174", "desk-reference.jpg", "JPG · 1.1 MB", "Desk"),
	newAttachmentSourcePhoto(attachmentOfficeJPEG, "1497366811353-6870744d04b2", "office-reference.jpg", "JPG · 940 KB", "Office"),
	newAttachmentSourcePhoto(attachmentPatioJPEG, "1500530855697-b586d89ba3ee", "patio-reference.jpg", "JPG · 1.6 MB", "Outdoor patio"),
	newAttachmentSourcePhoto(attachmentExteriorJPEG, "1494526585095-c41746248156", "house-exterior.jpg", "JPG · 1.4 MB", "House exterior"),
}
