package pdavoice

// APIDocs is the PDA voice chapter of the API reference, written like the
// reference itself (internal/gateway): a section sign for a backtick.
const APIDocs = `## PDA voices

Voices an admin installed on the server (such as the Subnautica PDA voices)
are speech models too: §"model": "subnautica-voice/pda-en"§ or
§subnautica-voice/pda-de§. They run on the server and cost nothing. List them
with §GET {{base}}/models?type=speech§ and use them with §POST /v1/audio/speech§.
`
