package discovery

// Protocol identifies how Agentic talks to an agent integration.
type Protocol string

const (
	// Native runs the CLI in a pseudo-terminal (PTY).
	Native Protocol = "PTY"
	// ACP uses the Agent Client Protocol over stdio.
	ACP Protocol = "ACP"
	// RPC uses Agentic's JSON-RPC app-server adapter over stdio.
	RPC Protocol = "RPC"
)

// Mode describes one launchable protocol mode of an integration.
type Mode struct {
	ID       string
	Protocol Protocol
	// Args are launch arguments that select the protocol. ACP and RPC receive
	// model selection over their protocol rather than through these arguments.
	Args []string
	// Model reports whether an explicit model can be selected for this mode.
	Model bool
	// ModelFlag is the PTY flag used to pass a model ID. Defaults to --model.
	ModelFlag string
}

// Resume describes a deterministic PTY session continuation mechanism.
type Resume struct {
	// Args is an argv template with one {session} placeholder. {model} may be
	// used for agents that accept a model flag with a specific session ID.
	Args []string
	// Flags contains optional extra flag sequences recognized in command-line
	// output. The sequence before {session} in Args is recognized automatically.
	Flags [][]string
	// Names overrides the executable names recognized in command-line output.
	Names []string
}

// Builtin is one built-in agent integration. It groups every protocol mode
// exposed for the same upstream product.
type Builtin struct {
	ID          string
	Name        string
	Description string
	// Base links companion executables (for example an ACP bridge binary) to
	// the primary integration ID. Empty means the integration is primary.
	Base         string
	Executables  []string
	Capabilities []Capability
	Modes        []Mode
	Resume       *Resume
	Install      string
	Docs         string
}

func mode(id string, protocol Protocol, model bool, args ...string) Mode {
	return Mode{ID: id, Protocol: protocol, Args: args, Model: model, ModelFlag: "--model"}
}

func pty(id string, model bool) Mode { return mode(id, Native, model) }

func acp(id string, args ...string) Mode { return mode(id, ACP, true, args...) }

func rpc(id string, args ...string) Mode { return mode(id, RPC, true, args...) }

func caps(values ...Capability) []Capability { return values }

var builtinList = []Builtin{
	{
		ID: "codex", Name: "OpenAI Codex", Description: "OpenAI's terminal AI coding agent.",
		Executables:  []string{"codex"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("codex", true), rpc("codex-rpc", "app-server")},
		Resume:       &Resume{Args: []string{"resume", "--model", "{model}", "{session}"}},
		Install:      "npm install -g @openai/codex",
		Docs:         "https://github.com/openai/codex",
	},
	{
		ID: "kilo", Name: "Kilo Code", Description: "Kilo Code autonomous coding agent.",
		Executables:  []string{"kilo"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("kilo", true), acp("kilo-acp", "acp")},
		Resume:       &Resume{Args: []string{"--session", "{session}", "--model", "{model}"}, Flags: [][]string{{"-s"}}},
		Install:      "npm install -g @kilocode/cli",
		Docs:         "https://kilo.ai/docs/cli",
	},
	{
		ID: "freebuff", Name: "Freebuff", Description: "Freebuff AI coding assistant.",
		Executables:  []string{"freebuff"},
		Capabilities: caps(CapChat, CapPTY, CapProjects),
		Modes:        []Mode{pty("freebuff", false)},
		Resume:       &Resume{Args: []string{"--continue", "{session}"}, Flags: [][]string{{"-c"}}},
		Install:      "npm install -g freebuff",
		Docs:         "https://codebuff.com",
	},
	{
		ID: "free-pi-cli", Name: "Free-Pi-CLI", Description: "Free-Pi command-line coding agent.",
		Executables:  []string{"free-pi-cli", "free_pi_cli"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapProjects),
		Modes:        []Mode{pty("free-pi-cli", true)},
		Resume:       &Resume{Args: []string{"--session", "{session}", "--model", "{model}"}, Flags: [][]string{{"-s"}}},
		Install:      "Install Free-Pi-CLI from its project release page.",
		Docs:         "https://github.com/Free-Pi-CLI",
	},
	{
		ID: "crush", Name: "Crush", Description: "Charm's terminal AI coding assistant.",
		Executables:  []string{"crush"},
		Capabilities: caps(CapChat, CapPTY, CapSockets, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("crush", false)},
		Resume:       &Resume{Args: []string{"--session", "{session}"}, Flags: [][]string{{"-s"}}},
		Install:      "npm install -g @charmland/crush",
		Docs:         "https://crush.charm.land",
	},
	{
		ID: "opencode", Name: "OpenCode", Description: "OpenCode terminal coding agent.",
		Executables:  []string{"opencode"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("opencode", true), acp("opencode-acp", "acp")},
		Resume:       &Resume{Args: []string{"--session", "{session}", "--model", "{model}"}, Flags: [][]string{{"-s"}}},
		Install:      "curl -fsSL https://opencode.ai/install | bash",
		Docs:         "https://opencode.ai/docs",
	},
	{
		ID: "claude-code", Name: "Claude Code", Description: "Anthropic's Claude Code terminal agent.",
		Executables:  []string{"claude", "claude-code"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("claude-code", true)},
		Resume:       &Resume{Args: []string{"--resume", "{session}", "--model", "{model}"}, Flags: [][]string{{"-r"}}},
		Install:      "npm install -g @anthropic-ai/claude-code",
		Docs:         "https://code.claude.com/docs",
	},
	{
		ID: "claude-code-acp", Base: "claude-code", Name: "Claude Code", Description: "Anthropic's Claude Code through the official ACP adapter.",
		Executables:  []string{"claude-agent-acp"},
		Capabilities: caps(CapChat, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{acp("claude-code-acp")},
		Install:      "npm install -g @agentclientprotocol/claude-agent-acp",
		Docs:         "https://github.com/agentclientprotocol/claude-agent-acp",
	},
	{
		ID: "gemini-cli", Name: "Gemini CLI", Description: "Google's Gemini command-line interface.",
		Executables:  []string{"gemini"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("gemini-cli", true), acp("gemini-cli-acp", "--acp")},
		Resume:       &Resume{Args: []string{"--resume", "{session}", "--model", "{model}"}, Flags: [][]string{{"-r"}}},
		Install:      "npm install -g @google/gemini-cli",
		Docs:         "https://geminicli.com/docs",
	},
	{
		ID: "aider", Name: "Aider", Description: "Aider AI pair programming in the terminal.",
		Executables:  []string{"aider"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("aider", true)},
		Install:      "python -m pip install aider-install && aider-install",
		Docs:         "https://aider.chat",
	},
	{
		ID: "goose", Name: "Goose", Description: "Block's Goose autonomous coding agent.",
		Executables:  []string{"goose"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("goose", true), acp("goose-acp", "acp")},
		Resume:       &Resume{Args: []string{"session", "--resume", "--session-id", "{session}"}, Flags: [][]string{{"--session-id"}}},
		Install:      "curl -fsSL https://github.com/block/goose/releases/download/stable/download_cli.sh | bash",
		Docs:         "https://block.github.io/goose/docs/guides/goose-cli-commands",
	},
	{
		ID: "pi", Name: "Pi", Description: "Pi AI coding assistant.",
		Executables:  []string{"pi"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapProjects),
		Modes:        []Mode{pty("pi", true)},
		Install:      "curl -fsSL https://pi.dev/install.sh | sh",
		Docs:         "https://pi.dev/docs/latest/cli",
	},
	{
		ID: "capy", Name: "Capy", Description: "Capy coding agent and Dock CLI.",
		Executables:  []string{"capy"},
		Capabilities: caps(CapChat, CapProjects),
		Modes:        []Mode{pty("capy", false)},
		Install:      "curl -fsSL https://downloads.capy.ai/stable/dock/install.sh | sh",
		Docs:         "https://docs.capy.ai/dock",
	},
	{
		ID: "cline", Name: "Cline CLI", Description: "Cline's terminal coding agent.",
		Executables:  []string{"cline"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("cline", true), acp("cline-acp", "--acp")},
		Resume:       &Resume{Args: []string{"--id", "{session}", "--model", "{model}"}},
		Install:      "npm install -g cline",
		Docs:         "https://docs.cline.bot/cli/cli-reference",
	},
	{
		ID: "qwen-code", Name: "Qwen Code", Description: "Qwen Code terminal coding agent.",
		Executables:  []string{"qwen"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("qwen-code", true), acp("qwen-code-acp", "--acp")},
		Resume:       &Resume{Args: []string{"--resume", "{session}", "--model", "{model}"}, Flags: [][]string{{"-r"}}},
		Install:      "npm install -g @qwen-code/qwen-code",
		Docs:         "https://qwenlm.github.io/qwen-code-docs",
	},
	{
		ID: "kimi-cli", Name: "Kimi CLI", Description: "Moonshot's Kimi Code CLI.",
		Executables:  []string{"kimi"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("kimi-cli", true), acp("kimi-cli-acp", "acp")},
		Resume:       &Resume{Args: []string{"--session", "{session}", "--model", "{model}"}, Flags: [][]string{{"-S"}, {"-s"}}},
		Install:      "Install Kimi Code CLI from https://www.kimi.com/code/docs/en/kimi-code-cli/",
		Docs:         "https://www.kimi.com/code/docs/en/kimi-code-cli/reference/kimi-command",
	},
	{
		ID: "openhands", Name: "OpenHands CLI", Description: "OpenHands terminal coding agent.",
		Executables:  []string{"openhands"},
		Capabilities: caps(CapChat, CapPTY, CapPermissions, CapProjects),
		Modes:        []Mode{pty("openhands", false), acp("openhands-acp", "acp")},
		Resume:       &Resume{Args: []string{"--resume", "{session}"}, Flags: [][]string{{"-r"}}},
		Install:      "Install OpenHands CLI from https://docs.openhands.dev/openhands/usage/cli/installation",
		Docs:         "https://docs.openhands.dev/openhands/usage/cli/command-reference",
	},
	{
		ID: "continue", Name: "Continue CLI", Description: "Continue's terminal coding agent (cn).",
		Executables:  []string{"cn", "continue"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("continue", true)},
		Install:      "npm install -g @continuedev/cli",
		Docs:         "https://docs.continue.dev/cli/quickstart",
	},
	{
		ID: "mistral-vibe", Name: "Mistral Vibe", Description: "Mistral's minimal terminal coding agent.",
		Executables:  []string{"vibe"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("mistral-vibe", true)},
		Resume:       &Resume{Args: []string{"--resume", "{session}", "--model", "{model}"}, Flags: [][]string{{"-r"}}},
		Install:      "curl -LsSf https://mistral.ai/vibe/install.sh | bash",
		Docs:         "https://docs.mistral.ai/vibe/code/cli",
	},
	{
		ID: "mistral-vibe-acp", Base: "mistral-vibe", Name: "Mistral Vibe", Description: "Mistral Vibe through its ACP server executable.",
		Executables:  []string{"vibe-acp"},
		Capabilities: caps(CapChat, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{acp("mistral-vibe-acp")},
		Install:      "curl -LsSf https://mistral.ai/vibe/install.sh | bash",
		Docs:         "https://github.com/mistralai/mistral-vibe/blob/main/docs/acp-setup.md",
	},
	{
		ID: "codebuff", Name: "Codebuff", Description: "Codebuff terminal coding agent.",
		Executables:  []string{"codebuff"},
		Capabilities: caps(CapChat, CapPTY, CapProjects),
		Modes:        []Mode{pty("codebuff", false)},
		Install:      "npm install -g codebuff",
		Docs:         "https://codebuff.com/docs",
	},
	{
		ID: "amp", Name: "Amp", Description: "Sourcegraph Amp terminal coding agent.",
		Executables:  []string{"amp"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("amp", true)},
		Resume:       &Resume{Args: []string{"threads", "continue", "{session}"}},
		Install:      "curl -fsSL https://ampcode.com/install.sh | bash",
		Docs:         "https://ampcode.com/docs/cli",
	},
	{
		ID: "amp-acp", Base: "amp", Name: "Amp", Description: "Amp through the amp-acp ACP adapter.",
		Executables:  []string{"amp-acp"},
		Capabilities: caps(CapChat, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{acp("amp-acp")},
		Install:      "npm install -g amp-acp",
		Docs:         "https://github.com/tao12345666333/amp-acp",
	},
	{
		ID: "auggie", Name: "Auggie", Description: "Augment Code's terminal coding agent.",
		Executables:  []string{"auggie"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("auggie", true), acp("auggie-acp", "--acp")},
		Resume:       &Resume{Args: []string{"--resume", "{session}", "--model", "{model}"}, Flags: [][]string{{"-r"}}},
		Install:      "npm install -g @augmentcode/auggie",
		Docs:         "https://docs.augmentcode.com/cli/reference",
	},
	{
		ID: "cursor-cli", Name: "Cursor CLI", Description: "Cursor's terminal coding agent.",
		Executables:  []string{"agent", "cursor-agent"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("cursor-cli", true), acp("cursor-cli-acp", "acp")},
		Resume:       &Resume{Args: []string{"--resume", "{session}", "--model", "{model}"}, Flags: [][]string{{"-r"}}},
		Install:      "curl https://cursor.com/install -fsS | bash",
		Docs:         "https://cursor.com/docs/cli",
	},
	{
		ID: "github-copilot", Name: "GitHub Copilot CLI", Description: "GitHub Copilot in the terminal.",
		Executables:  []string{"copilot"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("github-copilot", true), acp("github-copilot-acp", "--acp")},
		Resume:       &Resume{Args: []string{"--resume={session}", "--model", "{model}"}, Flags: [][]string{{"-r"}, {"--session-id"}}},
		Install:      "npm install -g @github/copilot",
		Docs:         "https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli",
	},
	{
		ID: "factory-droid", Name: "Factory Droid", Description: "Factory's Droid terminal coding agent.",
		Executables:  []string{"droid"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("factory-droid", true), acp("factory-droid-acp", "exec", "--output-format", "acp")},
		Resume:       &Resume{Args: []string{"--resume", "{session}", "--model", "{model}"}, Flags: [][]string{{"-r"}, {"--session-id"}}},
		Install:      "npm install -g droid",
		Docs:         "https://docs.factory.ai/cli/droid-exec/overview",
	},
	{
		ID: "codewhale", Name: "Codewhale", Description: "Codewhale terminal coding agent.",
		Executables:  []string{"codewhale"},
		Capabilities: caps(CapChat, CapPTY, CapPermissions, CapProjects),
		Modes:        []Mode{pty("codewhale", false), acp("codewhale-acp", "acp")},
		Resume:       &Resume{Args: []string{"resume", "{session}"}, Flags: [][]string{{"--resume"}, {"-r"}}},
		Install:      "npm install -g codewhale",
		Docs:         "https://codewhale.net/en/docs",
	},
	{
		ID: "reasonix", Name: "Reasonix", Description: "Reasonix terminal coding agent.",
		Executables:  []string{"reasonix"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("reasonix", true), acp("reasonix-acp", "acp")},
		Resume:       &Resume{Args: []string{"--resume", "{session}", "--model", "{model}"}, Flags: [][]string{{"-r"}}},
		Install:      "npm i -g reasonix",
		Docs:         "https://reasonix.io/docs/",
	},
	{
		ID: "jcode", Name: "jcode", Description: "jcode terminal coding agent.",
		Executables:  []string{"jcode"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("jcode", true), acp("jcode-acp", "acp")},
		Resume:       &Resume{Args: []string{"--resume", "{session}", "--model", "{model}"}},
		Install:      "curl -fsSL https://jcode.sh/install | bash",
		Docs:         "https://jcode.sh/docs",
	},
	{
		ID: "forgecode", Name: "ForgeCode", Description: "ForgeCode terminal coding agent.",
		Executables:  []string{"forge", "forgecode"},
		Capabilities: caps(CapChat, CapPTY, CapPermissions, CapProjects),
		Modes:        []Mode{pty("forgecode", false)},
		Resume:       &Resume{Args: []string{"--conversation-id", "{session}"}, Flags: [][]string{{"conversation", "resume"}}},
		Install:      "curl -fsSL https://forgecode.dev/cli | sh",
		Docs:         "https://forgecode.dev/docs",
	},
	{
		ID: "kiro-cli", Name: "Kiro CLI", Description: "Kiro's terminal coding agent.",
		Executables:  []string{"kiro-cli", "kiro"},
		Capabilities: caps(CapChat, CapPTY, CapModels, CapPermissions, CapProjects),
		Modes:        []Mode{pty("kiro-cli", true), acp("kiro-cli-acp", "acp")},
		Resume:       &Resume{Args: []string{"chat", "--resume-id", "{session}", "--model", "{model}"}, Flags: [][]string{{"--resume-id"}}},
		Install:      "curl -fsSL https://cli.kiro.dev/install | bash",
		Docs:         "https://kiro.dev/docs/cli/reference",
	},
}

// Builtins maps integration and companion IDs to metadata.
var Builtins = map[string]Builtin{}

// BuiltinList preserves stable catalog order.
var BuiltinList []Builtin

func init() {
	KnownAgents = map[string]Agent{}
	for _, b := range builtinList {
		Builtins[b.ID] = b
		BuiltinList = append(BuiltinList, b)
		for _, exe := range b.Executables {
			KnownAgents[exe] = Agent{
				ID:           b.ID,
				Name:         b.Name,
				Description:  b.Description,
				Executable:   exe,
				Basename:     exe,
				Capabilities: append([]Capability(nil), b.Capabilities...),
			}
		}
	}
}
