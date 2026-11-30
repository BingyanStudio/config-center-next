"use client"

import { lazy, Suspense, useEffect, useRef, useState } from "react"
import type { editor } from "monaco-editor"
import { Minimize2, Maximize2, AlignLeft } from "lucide-react"
import { createPortal } from "react-dom"
import { darkEditorTheme, lightEditorTheme, editorOptions } from "@config"

import { Button } from "~/components/ui/button"
import { ActionTooltip } from "~/components/ui/tooltip"
import { cn } from "~/lib/utils"

const Editor = lazy(() => import("./monaco.client"))

type CodeEditorProps = {
  value: string
  onChange: (value: string) => void
  language?: string
  height?: number | string
  disabled?: boolean
  className?: string
}

export function CodeEditor({
  value,
  onChange,
  language = "plaintext",
  height = 224,
  disabled = false,
  className,
}: CodeEditorProps) {
  const [editorTheme, setEditorTheme] = useState<
    "config-light" | "config-dark"
  >("config-light")
  const [isFullscreen, setIsFullscreen] = useState(false)
  const [mounted, setMounted] = useState(false)
  const editorRef = useRef<editor.IStandaloneCodeEditor | null>(null)

  const handleBeforeMount = (monaco: { editor: typeof editor }) => {
    monaco.editor.defineTheme("config-light", lightEditorTheme)
    monaco.editor.defineTheme("config-dark", darkEditorTheme)
  }

  const handleEditorMount = (editorInstance: editor.IStandaloneCodeEditor) => {
    editorRef.current = editorInstance
  }

  const handleFormat = async () => {
    if (disabled) return
    await editorRef.current?.getAction("editor.action.formatDocument")?.run()
  }

  useEffect(() => {
    const media = window.matchMedia("(prefers-color-scheme: dark)")
    const applyTheme = () =>
      setEditorTheme(media.matches ? "config-dark" : "config-light")
    applyTheme()
    media.addEventListener("change", applyTheme)
    return () => media.removeEventListener("change", applyTheme)
  }, [])

  useEffect(() => {
    setMounted(true)
  }, [])

  useEffect(() => {
    if (!isFullscreen) return

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") setIsFullscreen(false)
    }
    const prevOverflow = document.body.style.overflow
    document.body.style.overflow = "hidden"
    window.addEventListener("keydown", onKeyDown)

    return () => {
      document.body.style.overflow = prevOverflow
      window.removeEventListener("keydown", onKeyDown)
    }
  }, [isFullscreen])

  const formatButton = (
    <ActionTooltip
      content={disabled ? "只读模式" : "格式化（Shift+Alt+F）"}
    >
      <Button
        type="button"
        size="icon-sm"
        variant="outline"
        className={cn(
          "z-10",
          isFullscreen
            ? "h-8 w-8 border-border/70 bg-background/80 backdrop-blur-sm hover:bg-accent"
            : "absolute top-2 right-10"
        )}
        onClick={handleFormat}
        disabled={disabled}
        focusableWhenDisabled={disabled}
        aria-label="格式化文档"
      >
        <AlignLeft />
      </Button>
    </ActionTooltip>
  )

  const toggleButton = (
    <ActionTooltip content={isFullscreen ? "退出全屏（Esc）" : "全屏编辑"}>
      <Button
        type="button"
        size="icon-sm"
        variant="outline"
        className={cn(
          "z-10",
          isFullscreen
            ? "h-8 w-8 border-border/70 bg-background/80 backdrop-blur-sm hover:bg-accent"
            : "absolute top-2 right-2"
        )}
        onClick={() => setIsFullscreen((v) => !v)}
        aria-label={isFullscreen ? "退出全屏编辑" : "全屏编辑"}
      >
        {isFullscreen ? <Minimize2 /> : <Maximize2 />}
      </Button>
    </ActionTooltip>
  )

  const editorHeight = isFullscreen ? "calc(100dvh - 8rem)" : height
  const loading = (
    <div
      style={{ height: editorHeight }}
      role="status"
      aria-label="正在加载编辑器"
    />
  )
  const editorNode = mounted ? (
    <Suspense fallback={loading}>
      <Editor
        height={editorHeight}
        loading={loading}
        language={language}
        theme={editorTheme}
        beforeMount={handleBeforeMount}
        onMount={handleEditorMount}
        value={value}
        onChange={(next) => onChange(next ?? "")}
        options={{
          readOnly: disabled,
          ...editorOptions,
          scrollBeyondLastLine: false,
          lineNumbersMinChars: 3,
          padding: { top: 10, bottom: 10 },
          overviewRulerLanes: 0,
          folding: true,
          foldingHighlight: true,
          guides: {
            indentation: true,
          },
          bracketPairColorization: {
            enabled: true,
          },
          quickSuggestions: true,
          suggestOnTriggerCharacters: true,
          formatOnPaste: true,
          formatOnType: true,
          scrollbar: {
            verticalScrollbarSize: 8,
            horizontalScrollbarSize: 8,
          },
        }}
        className="font-mono!"
      />
    </Suspense>
  ) : (
    loading
  )

  return (
    <>
      {!isFullscreen ? (
        <div
          data-vaul-no-drag=""
          className={cn(
            "relative overflow-hidden rounded-lg border border-input bg-background",
            className
          )}
        >
          {formatButton}
          {toggleButton}
          {editorNode}
        </div>
      ) : null}
      {mounted && isFullscreen
        ? createPortal(
            <div className="fixed inset-0 z-70">
              <div
                className="absolute inset-0 bg-black/45 backdrop-blur-[2px]"
                onClick={() => setIsFullscreen(false)}
                aria-hidden="true"
              />
              <div className="absolute inset-3 overflow-hidden rounded-lg border border-border/70 bg-background shadow-xs ring-1 ring-black/10 sm:inset-8">
                <div className="flex h-9 items-center justify-between border-b border-border/70 bg-muted/35 px-3 pr-1">
                  <div className="flex min-w-0 items-center gap-2">
                    <span className="truncate text-sm font-medium text-foreground">
                      编辑配置
                    </span>
                    <span className="text-sm text-muted-foreground sm:inline">
                      {language.toUpperCase()}
                    </span>
                  </div>
                  <div className="flex items-center gap-1">
                    {formatButton}
                    {toggleButton}
                  </div>
                </div>
                <div className="h-[calc(100%-2.25rem)]">{editorNode}</div>
              </div>
            </div>,
            document.body
          )
        : null}
    </>
  )
}
