package media

import (
	"errors"
	"os"

	"github.com/yourusername/gotelethon/mtproto"
)

// SendVideo uploads and sends a video to a chat.
func SendVideo(
	session *mtproto.Session,
	chatID int64,
	path string,
) error {

	if !session.IsAuthorized() {
		return errors.New("client is not authorized")
	}

	if _, err := os.Stat(path); err != nil {
		return err
	}

	// TODO:
	// - split file into chunks
	// - upload via upload.saveFilePart
	// - send via messages.sendMedia

	return nil
}
