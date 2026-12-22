/*
 * SPDX-FileCopyrightText: 2026 Pagefault Games
 * SPDX-FileContributor: SirzBenjie
 *
 * SPDX-License-Identifier: AGPL-3.0-or-later
 */

package commands

import (
	"fmt"

	"github.com/amatsagu/tempest"
	"github.com/pagefaultgames/ticketune/utils"
)

const infoMismatchCommandDescription = "Inform the user that the provided username's data does not match what they wrote."

const infoMismatchTemplate = "The account data for `%s` does not align with what you've described. " +
	"It is likely that you are misremembering your username.\n" +
	"If you remember another username, let us know and we can try that as well."

const infoMismatchWithReplacementTemplate = "The account data for `%s` does not align with what you've described.\n" +
	"However, `%s` does. Would you like us to link your Discord to `%[2]s` instead?"

var MismatchedUsernameParameter = tempest.CommandOption{
	Type: tempest.STRING_OPTION_TYPE,

	Name:        "mismatched-username",
	Description: "The username that did not match the account data",
	Required:    true,
}

var ReplacementUsernameParameter = tempest.CommandOption{
	Type:        tempest.STRING_OPTION_TYPE,
	Name:        "replacement-username",
	Description: "A username that does match the account data",
	Required:    false,
}

var InfoMismatchCommand = tempest.Command{
	Name:        "info-mismatch",
	Description: infoMismatchCommandDescription,
	Options: []tempest.CommandOption{
		MismatchedUsernameParameter,
		ReplacementUsernameParameter,
		NO_PING_OPTION,
		PREVIEW_OPTION,
	},
	SlashCommandHandler: func(itx *tempest.CommandInteraction) {
		mismatchedUsername, err := utils.GetOption[string](itx, "mismatched-username", true)
		if err != nil {
			return
		}

		replacementUsername, err := utils.GetOption[string](itx, "replacement-username", false)
		var content string

		// Assume error means replacement option was not provided
		if err != nil {
			content = fmt.Sprintf(infoMismatchTemplate, mismatchedUsername)
		} else {

			content = fmt.Sprintf(infoMismatchWithReplacementTemplate, mismatchedUsername, replacementUsername, replacementUsername)
		}
		utils.SayCommandTemplate(itx, content, "The user has been informed about the mismatch.")
	},
	Contexts: []tempest.InteractionContextType{tempest.GUILD_CONTEXT_TYPE},
}
