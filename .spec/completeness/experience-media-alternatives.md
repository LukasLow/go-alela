# Captions and media alternatives

Status: External

Users need to understand an audio or video asset without relying on hearing or sight alone.

## Current behavior

Alela can serve media under `/static/` and render native `<audio>`, `<video>` and `<track>` elements in authored templates. See [static routing](../../pkg/routes/README.md) and [template support](../../pkg/compiler/README.md).

## Release decision

Provide accurate captions, transcripts and descriptions as appropriate. Set track labels and languages and keep controls reachable by keyboard. Alela does not generate media alternatives.

## Verification

Mute the video and check caption timing, speaker changes and important non-speech cues. Confirm that the transcript is directly discoverable with a keyboard.
