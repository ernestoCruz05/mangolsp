use zed_extension_api::{self as zed, Command, LanguageServerId, Result, Worktree};

struct MangoExtension;

impl zed::Extension for MangoExtension {
    fn new() -> Self {
        Self
    }

    fn language_server_command(
        &mut self,
        _language_server_id: &LanguageServerId,
        worktree: &Worktree,
    ) -> Result<Command> {
        let command = worktree.which("mangolsp").ok_or_else(|| {
            "mangolsp not found on $PATH. Install it with: \
             go install github.com/ernestoCruz05/mangolsp/cmd/mangolsp@latest"
                .to_string()
        })?;

        Ok(Command {
            command,
            args: Vec::new(),
            // The server takes no configuration, but inheriting the shell
            // environment keeps behaviour consistent with running mangolsp
            // from a terminal.
            env: worktree.shell_env(),
        })
    }
}

zed::register_extension!(MangoExtension);
