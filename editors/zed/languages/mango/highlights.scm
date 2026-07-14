; Node names come from tree-sitter-ini (justinmk/tree-sitter-ini), pinned in
; extension.toml. mango configs use no [sections], so section_name is omitted.

(comment) @comment

(setting
  (setting_name) @property)

(setting
  (setting_value) @string)

"=" @operator
