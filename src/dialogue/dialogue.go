package dialogue

import (
	"errors"

	"github.com/ncruces/zenity"
)

func RenderDialogue(title string, placeholder string) (string, error) {
	userInput, err := zenity.Entry(
		placeholder,
		zenity.Title(title),
	)

	if err != nil {
		if errors.Is(err, zenity.ErrCanceled) {
			return "", nil
		}

		return "", err
	}

	return userInput, nil
}
