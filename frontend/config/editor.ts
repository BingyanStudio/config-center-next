import type { editor } from "monaco-editor"

/** 代码编辑器的通用显示选项。 */
export const editorOptions = {
  fontSize: 13,
  fontFamily: '"IBM Plex Mono", monospace',
  wordWrap: "on",
  minimap: { enabled: false },
} satisfies editor.IStandaloneEditorConstructionOptions

export const lightEditorTheme: editor.IStandaloneThemeData = {
  base: "vs",
  inherit: true,
  rules: [
    { token: "comment", foreground: "74736E", fontStyle: "italic" },
    { token: "string", foreground: "58734E" },
    { token: "string.key.json", foreground: "455A70" },
    { token: "string.value.json", foreground: "58734E" },
    { token: "number", foreground: "966837" },
    { token: "keyword", foreground: "805E79" },
    { token: "delimiter", foreground: "777671" },
  ],
  colors: {
    "editor.background": "#FFFFFF",
    "editor.foreground": "#37352F",
    "editorLineNumber.foreground": "#A3A29C",
    "editorLineNumber.activeForeground": "#686762",
    "editorCursor.foreground": "#686762",
    "editor.selectionBackground": "#C8C8C880",
    "editor.inactiveSelectionBackground": "#D9D9D780",
    "editor.selectionHighlightBackground": "#E7E7E580",
    "editor.lineHighlightBackground": "#F5F5F3",
    "editorIndentGuide.background1": "#EAEAE8",
    "editorIndentGuide.activeBackground1": "#C7C7C2",
    "editorWidget.background": "#FFFFFF",
    "editorWidget.border": "#E2E2DF",
    "editorSuggestWidget.selectedBackground": "#EEEEEC",
    "editorHoverWidget.background": "#FFFFFF",
    "editorHoverWidget.border": "#E2E2DF",
    "scrollbarSlider.background": "#68676235",
    "scrollbarSlider.hoverBackground": "#68676260",
    "scrollbarSlider.activeBackground": "#68676280",
  },
}

export const darkEditorTheme: editor.IStandaloneThemeData = {
  base: "vs-dark",
  inherit: true,
  rules: [
    { token: "comment", foreground: "969691", fontStyle: "italic" },
    { token: "string", foreground: "A8C49A" },
    { token: "string.key.json", foreground: "A8BBCD" },
    { token: "string.value.json", foreground: "A8C49A" },
    { token: "number", foreground: "D3AD7E" },
    { token: "keyword", foreground: "C2A4BA" },
    { token: "delimiter", foreground: "AAAAA7" },
  ],
  colors: {
    "editor.background": "#151515",
    "editor.foreground": "#E8E8E6",
    "editorLineNumber.foreground": "#777774",
    "editorLineNumber.activeForeground": "#BDBDB9",
    "editorCursor.foreground": "#D0D0CC",
    "editor.selectionBackground": "#77777780",
    "editor.inactiveSelectionBackground": "#55555580",
    "editor.selectionHighlightBackground": "#66666650",
    "editor.lineHighlightBackground": "#202020",
    "editorIndentGuide.background1": "#343434",
    "editorIndentGuide.activeBackground1": "#60605D",
    "editorWidget.background": "#202020",
    "editorWidget.border": "#393939",
    "editorSuggestWidget.selectedBackground": "#383838",
    "editorHoverWidget.background": "#202020",
    "editorHoverWidget.border": "#393939",
    "scrollbarSlider.background": "#AAAAA735",
    "scrollbarSlider.hoverBackground": "#AAAAA760",
    "scrollbarSlider.activeBackground": "#AAAAA780",
  },
}
