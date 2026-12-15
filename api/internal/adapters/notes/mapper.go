package notes

import (
	"time"

	agentv1 "shared/pkg/proto/agent/v1"

	"github.com/qury53/GC_learn/api/internal/core/ports"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func fromProtoNote(note *agentv1.Note) ports.Note {
	if note == nil {
		return ports.Note{}
	}

	return ports.Note{
		ID:              note.GetId(),
		Title:           note.GetTitle(),
		Content:         note.GetContent(),
		Source:          noteSourceFromProto(note.GetSource()),
		ChatID:          note.ChatId,
		SourceMessageID: note.SourceMessageId,
		Version:         note.GetVersion(),
		CreatedAt:       protoTime(note.GetCreatedAt()),
		UpdatedAt:       protoTime(note.GetUpdatedAt()),
	}
}

func noteSourceFromProto(source agentv1.NoteSource) ports.NoteSource {
	switch source {
	case agentv1.NoteSource_NOTE_SOURCE_MANUAL:
		return ports.NoteSourceManual
	case agentv1.NoteSource_NOTE_SOURCE_MESSAGE:
		return ports.NoteSourceMessage
	default:
		return ports.NoteSourceUnspecified
	}
}

func noteSourceToProto(source ports.NoteSource) agentv1.NoteSource {
	switch source {
	case ports.NoteSourceManual:
		return agentv1.NoteSource_NOTE_SOURCE_MANUAL
	case ports.NoteSourceMessage:
		return agentv1.NoteSource_NOTE_SOURCE_MESSAGE
	default:
		return agentv1.NoteSource_NOTE_SOURCE_UNSPECIFIED
	}
}

func protoTime(value *timestamppb.Timestamp) time.Time {
	if value == nil {
		return time.Time{}
	}

	return value.AsTime()
}
