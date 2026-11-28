package conversation

import "github.com/pylogmon/shadcn-ui-mygo/pkg/theme"

type attachmentStyle struct {
	media, gap, font, line       float32
	contentX, contentY, mediaPad float32
	cardRadius, mediaRadius      float32
	focusAlpha                   float32
}

func attachmentStyleOf(preset theme.Style, size AttachmentSize) attachmentStyle {
	s := attachmentStyle{
		media: 40, gap: 8, font: 14, line: 20.0 / 14, contentX: 10, contentY: 8, mediaPad: 8,
		cardRadius: 1.4, mediaRadius: 1, focusAlpha: .5,
	}
	switch size {
	case AttachmentSmall:
		s.media, s.gap, s.font, s.line = 32, 10, 12, 4.0/3
		s.contentX, s.contentY, s.mediaPad = 8, 6, 6
	case AttachmentExtraSmall:
		s.media, s.gap, s.font, s.line = 28, 6, 12, 4.0/3
		s.contentX, s.contentY, s.mediaPad = 6, 4, 4
		s.cardRadius, s.mediaRadius = 1, .8
	}
	switch preset.Normalized() {
	case theme.StyleLyra, theme.StyleMira:
		if size != AttachmentExtraSmall {
			s.contentX, s.contentY, s.mediaPad = s.contentX-2, s.contentY-2, s.mediaPad-2
			s.font, s.line = 12, 4.0/3
		}
		s.cardRadius, s.mediaRadius = 0, 0
		if preset == theme.StyleMira {
			s.cardRadius, s.mediaRadius, s.focusAlpha = 1, .8, .3
			if size == AttachmentExtraSmall {
				s.cardRadius, s.mediaRadius = .8, .6
			}
		}
	case theme.StyleLuma:
		s.cardRadius, s.mediaRadius, s.focusAlpha = 2.2, 1.8, .3
		if size == AttachmentExtraSmall {
			s.cardRadius, s.mediaRadius = 1.8, 1.4
		}
	case theme.StyleMaia:
		s.cardRadius, s.mediaRadius = 1.8, 1.4
		if size == AttachmentExtraSmall {
			s.cardRadius, s.mediaRadius = 1.4, 1
		}
	case theme.StyleRhea:
		s.cardRadius, s.focusAlpha = 1.8, .3
		if size == AttachmentExtraSmall {
			s.cardRadius = 1.4
		}
	case theme.StyleSera:
		s.contentX, s.contentY, s.mediaPad = s.contentX+2, s.contentY+2, s.mediaPad+2
		s.cardRadius, s.mediaRadius, s.focusAlpha = 0, 0, .3
	}
	return s
}
