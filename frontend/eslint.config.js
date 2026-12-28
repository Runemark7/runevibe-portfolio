import js from "@eslint/js";
import globals from "globals";
import tseslint from "typescript-eslint";
import reactHooks from "eslint-plugin-react-hooks";
import reactRefresh from "eslint-plugin-react-refresh";

export default tseslint.config(
  {
    ignores: ["dist", "src/api/schema.d.ts"],
  },
  {
    files: ["**/*.{ts,tsx}"],
    extends: [js.configs.recommended, tseslint.configs.recommended],
    languageOptions: {
      ecmaVersion: 2022,
      globals: globals.browser,
    },
    plugins: {
      "react-hooks": reactHooks,
      "react-refresh": reactRefresh,
    },
    rules: {
      ...reactHooks.configs.recommended.rules,
      "react-refresh/only-export-components": ["warn", { allowConstantExport: true }],
      "@typescript-eslint/no-unused-vars": [
        "error",
        { argsIgnorePattern: "^_", varsIgnorePattern: "^_" },
      ],
      "no-restricted-syntax": [
        "error",
        // Only files that declare a class. Components and hooks stay functions.
        ...["FunctionDeclaration", "VariableDeclaration > VariableDeclarator[init.type=/^(ArrowFunction|Function)Expression$/]"].flatMap(
          (helper) =>
            ["Program:has(ClassDeclaration) > ", "Program:has(ClassDeclaration) > ExportNamedDeclaration > "].map(
              (scope) => ({
                selector: `${scope}${helper}[id.name=/^(?!use[A-Z])[a-z]/]`,
                message: "This file declares a class. Make the helper a static method of it.",
              }),
            ),
        ),
      ],
    },
  },
  {
    files: ["src/**/*.{ts,tsx}"],
    ignores: ["src/ui/**/*.{ts,tsx}"],
    rules: {
      "no-restricted-imports": [
        "error",
        {
          patterns: [
            {
              group: ["@patternfly/*", "@patternfly/**"],
              message:
                "Import PatternFly only from src/ui. Pages and features use the ui wrappers so the design system can be swapped.",
            },
          ],
        },
      ],
    },
  },
);
