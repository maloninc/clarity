# Clarity Grammar Reference

Use this file when you need the current surface syntax or want to validate whether a Clarity example follows the expected format.

## Notes

- This grammar is intended as a stable input format for Agent Skills.
- It is not yet a parser-complete language specification.
- `flow` is branch-aware and supports a small control skeleton.
- `effects: none` is a special-case syntax for side-effect-free functions.

## Current BNF

```bnf
<program> ::= { <module-decl> | <import-decl> | <external-decl> | <type-decl> | <function-decl> }

<module-decl> ::= "module" <qualified-identifier>

<import-decl> ::= "import" <qualified-identifier> [ "." "*" ]

<external-decl> ::= "external" <identifier> ":" <text-line>

<type-decl> ::= "type" <identifier> "=" "struct" "{" { <field-decl> } "}"
              | "type" <identifier> "=" "enum" "{" { <enum-variant> } "}"
              | "type" <identifier> "=" <type-ref>

<field-decl> ::= <identifier> ":" <type-ref>

<enum-variant> ::= <identifier>

<function-decl> ::= "function" <identifier> "(" [ <param-list> ] ")" "->" <type-ref>
                    { <function-section> }

<param-list> ::= <param> { "," <param> }

<param> ::= <identifier> ":" <type-ref>

<type-ref> ::= <identifier>
             | <qualified-identifier>
             | "List" "<" <type-ref> ">"
             | "Int"
             | "Bool"
             | "String"
             | "Unit"
             | "Float"

<function-section> ::= <intent-section>
                     | <assumes-section>
                     | <requires-section>
                     | <effects-section>
                     | <failure-section>
                     | <flow-section>
                     | <implementation-section>

<intent-section> ::= "intent:" <text-block>

<assumes-section> ::= "assumes:" { <expr> }

<requires-section> ::= "requires:" { <expr> }

<effects-section> ::= "effects:" "none"
                    | "effects:" { <effect-decl> }

<failure-section> ::= "failure:" { <failure-decl> }

<flow-section> ::= "flow:" { <flow-step> }

<implementation-section> ::= "implementation:" { <stmt> }
                           | "implementation" "generated:" { <stmt> }
                           | "implementation" "locked:" { <stmt> }

<effect-decl> ::= <effect-kind> <qualified-identifier>

<effect-kind> ::= "read"
                | "write"
                | "append"
                | "send"
                | "publish"
                | "call"

<failure-decl> ::= <identifier> "when" <expr>

<flow-step> ::= <flow-text-step>
              | <flow-if-step>
              | <flow-for-each-step>
              | <flow-fail-step>
              | <flow-return-step>

<flow-text-step> ::= <text-line>

<flow-if-step> ::= "if" <flow-condition> ":" { <flow-step> } [ "else:" { <flow-step> } ]

<flow-for-each-step> ::= "for" "each" <identifier> "in" <flow-subject> ":" { <flow-step> }

<flow-fail-step> ::= "fail" <identifier>

<flow-return-step> ::= "return" <text-line>

<flow-condition> ::= <text-line>

<flow-subject> ::= <text-line>

<stmt> ::= <let-stmt>
         | <return-stmt>
         | <fail-stmt>
         | <expr-stmt>
         | <if-stmt>

<let-stmt> ::= "let" <identifier> "=" <expr>

<return-stmt> ::= "return" <expr>

<fail-stmt> ::= "fail" <identifier>

<expr-stmt> ::= <expr>

<if-stmt> ::= "if" <expr> ":" { <stmt> } [ "else:" { <stmt> } ]

<expr> ::= <literal>
         | <identifier>
         | <qualified-identifier>
         | <field-access>
         | <call-expr>
         | <binary-expr>
         | "!" <expr>
         | "(" <expr> ")"

<field-access> ::= <expr> "." <identifier>

<call-expr> ::= <expr> "(" [ <arg-list> ] ")"

<arg-list> ::= <expr> { "," <expr> }

<binary-expr> ::= <expr> <binary-op> <expr>

<binary-op> ::= "+"
              | "-"
              | "*"
              | "/"
              | "=="
              | "!="
              | ">"
              | ">="
              | "<"
              | "<="
              | "&&"
              | "||"

<qualified-identifier> ::= <identifier> { "." <identifier> }
```
