package telegoutil

import (
	"fmt"
	"strings"

	"github.com/mymmrac/telego"
)

// MessageEntityCollection represents text and slice of [telego.MessageEntity] associated with it
type MessageEntityCollection struct {
	text     string
	entities []telego.MessageEntity
}

// Entity creates new [MessageEntityCollection] with provided text and no entities
func Entity(text string) MessageEntityCollection {
	return MessageEntityCollection{
		text: text,
	}
}

// Entityf creates new [MessageEntityCollection] with the provided format and args and no entities
func Entityf(format string, args ...any) MessageEntityCollection {
	return MessageEntityCollection{
		text: fmt.Sprintf(format, args...),
	}
}

// Text returns text associated with a collection
func (c MessageEntityCollection) Text() string {
	return c.text
}

// Entities return message entities associated with a collection
func (c MessageEntityCollection) Entities() []telego.MessageEntity {
	return c.entities
}

// SetOffset sets offset for all entities
func (c MessageEntityCollection) SetOffset(offset int) {
	for i := range c.entities {
		c.entities[i].Offset = offset
	}
}

func (c MessageEntityCollection) with(entity telego.MessageEntity) MessageEntityCollection {
	entities := make([]telego.MessageEntity, len(c.entities), len(c.entities)+1)
	copy(entities, c.entities)
	c.entities = append(entities, entity)
	return c
}

// Mention assigns mention entity and returns a new collection
func (c MessageEntityCollection) Mention() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeMention,
		Length: UTF16TextLen(c.text),
	})
}

// Hashtag assigns hashtag entity and returns a new collection
func (c MessageEntityCollection) Hashtag() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeHashtag,
		Length: UTF16TextLen(c.text),
	})
}

// Cashtag assigns cashtag entity and returns a new collection
func (c MessageEntityCollection) Cashtag() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeCashtag,
		Length: UTF16TextLen(c.text),
	})
}

// BotCommand assigns bot command entity and returns a new collection
func (c MessageEntityCollection) BotCommand() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeBotCommand,
		Length: UTF16TextLen(c.text),
	})
}

// URL assigns url entity and returns a new collection
func (c MessageEntityCollection) URL() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeURL,
		Length: UTF16TextLen(c.text),
	})
}

// Email assigns email entity and returns a new collection
func (c MessageEntityCollection) Email() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeEmail,
		Length: UTF16TextLen(c.text),
	})
}

// PhoneNumber assigns phone number entity and returns a new collection
func (c MessageEntityCollection) PhoneNumber() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypePhoneNumber,
		Length: UTF16TextLen(c.text),
	})
}

// BankCardNumber assigns bank card number entity and returns a new collection
func (c MessageEntityCollection) BankCardNumber() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeBankCardNumber,
		Length: UTF16TextLen(c.text),
	})
}

// TonAddress assigns TON address entity and returns a new collection
func (c MessageEntityCollection) TonAddress() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeTonAddress,
		Length: UTF16TextLen(c.text),
	})
}

// Bold assigns bold entity and returns a new collection
func (c MessageEntityCollection) Bold() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeBold,
		Length: UTF16TextLen(c.text),
	})
}

// Italic assigns italic entity and returns a new collection
func (c MessageEntityCollection) Italic() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeItalic,
		Length: UTF16TextLen(c.text),
	})
}

// Underline assigns underline entity and returns a new collection
func (c MessageEntityCollection) Underline() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeUnderline,
		Length: UTF16TextLen(c.text),
	})
}

// Strikethrough assigns strikethrough entity and returns a new collection
func (c MessageEntityCollection) Strikethrough() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeStrikethrough,
		Length: UTF16TextLen(c.text),
	})
}

// Spoiler assigns spoiler entity and returns a new collection
func (c MessageEntityCollection) Spoiler() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeSpoiler,
		Length: UTF16TextLen(c.text),
	})
}

// Blockquote assigns blockquote entity and returns a new collection
func (c MessageEntityCollection) Blockquote() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeBlockquote,
		Length: UTF16TextLen(c.text),
	})
}

// ExpandableBlockquote assigns expandable blockquote entity and returns a new collection
func (c MessageEntityCollection) ExpandableBlockquote() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeExpandableBlockquote,
		Length: UTF16TextLen(c.text),
	})
}

// Code assigns code entity and returns a new collection
func (c MessageEntityCollection) Code() MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeCode,
		Length: UTF16TextLen(c.text),
	})
}

// Pre assigns pre entity with language and returns a new collection
func (c MessageEntityCollection) Pre(language string) MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:     telego.EntityTypePre,
		Length:   UTF16TextLen(c.text),
		Language: language,
	})
}

// TextLink assigns text link entity with URL and returns a new collection
func (c MessageEntityCollection) TextLink(url string) MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeTextLink,
		Length: UTF16TextLen(c.text),
		URL:    url,
	})
}

// TextMention assigns text mention entity with user and returns a new collection
func (c MessageEntityCollection) TextMention(user *telego.User) MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeTextMention,
		Length: UTF16TextLen(c.text),
		User:   user,
	})
}

// TextMentionWithID assigns text mention entity with just user ID and returns a new collection
func (c MessageEntityCollection) TextMentionWithID(userID int64) MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:   telego.EntityTypeTextMention,
		Length: UTF16TextLen(c.text),
		User:   &telego.User{ID: userID},
	})
}

// CustomEmoji assigns custom emoji entity and returns a new collection
func (c MessageEntityCollection) CustomEmoji(emojiID string) MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:          telego.EntityTypeCustomEmoji,
		Length:        UTF16TextLen(c.text),
		CustomEmojiID: emojiID,
	})
}

// DateTime assigns date-time entity and returns a new collection
func (c MessageEntityCollection) DateTime(unixTime int64, format string) MessageEntityCollection {
	return c.with(telego.MessageEntity{
		Type:           telego.EntityTypeDateTime,
		Length:         UTF16TextLen(c.text),
		UnixTime:       unixTime,
		DateTimeFormat: format,
	})
}

// MessageEntities converts entity collections into the text and slice of [telego.MessageEntity] associated with text
// Note: Entity length is not trimmed as described in docs on purpose, Telegram still handles all entities perfectly
// fine, but trimming their length actually limits what can be sent
func MessageEntities(entityCollections ...MessageEntityCollection) (string, []telego.MessageEntity) {
	text := strings.Builder{}
	entities := make([]telego.MessageEntity, 0, len(entityCollections))

	for _, collection := range entityCollections {
		collection.SetOffset(UTF16TextLen(text.String()))
		entities = append(entities, collection.Entities()...)

		_, _ = text.WriteString(collection.Text())
	}

	return text.String(), entities
}

// UTF16TextLen returns length of a UTF-16 text
// Credit: https://core.telegram.org/api/entities#computing-entity-length
//
//nolint:mnd
func UTF16TextLen(text string) int {
	length := 0
	for _, b := range []byte(text) {
		if (b & 0xc0) != 0x80 {
			length++
			if b >= 0xf0 {
				length++
			}
		}
	}
	return length
}
