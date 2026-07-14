const { LanguageClient } = require('vscode-languageclient/node');

let client;

exports.activate = function activate() {
  client = new LanguageClient(
    'mangolsp',
    'mango LSP',
    { command: 'mangolsp' },
    { documentSelector: [{ language: 'mango' }] }
  );
  client.start();
};

exports.deactivate = function deactivate() {
  return client ? client.stop() : undefined;
};
