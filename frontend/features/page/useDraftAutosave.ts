"use client";

import { useCallback, useEffect, useRef, useState } from "react";

import { ApiError } from "@/shared/api/client";

import { useSaveDraft } from "./hooks";
import {
  editorStateFromDraft,
  sameContent,
  type EditorState,
  type PageDraft,
} from "./model";

export type AutosaveStatus = "saved" | "dirty" | "saving" | "conflict";

/**
 * Autosaves the editor into the caller's draft. It never creates a version and
 * it never overwrites a save that arrived with a newer draft version.
 */
export function useDraftAutosave({
  siteID,
  pageID,
  initial,
  initialVersion,
  enabled,
}: {
  siteID: string;
  pageID: string;
  initial: EditorState;
  initialVersion: number;
  enabled: boolean;
}) {
  const mutation = useSaveDraft(siteID, pageID);
  const mutateRef = useRef(mutation.mutate);
  useEffect(() => {
    mutateRef.current = mutation.mutate;
  }, [mutation.mutate]);

  const [editor, setEditorState] = useState(initial);
  const [saved, setSavedState] = useState(initial);
  const [version, setVersionState] = useState(initialVersion);
  const [conflict, setConflictState] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const editorRef = useRef(editor);
  const savedRef = useRef(saved);
  const versionRef = useRef(version);
  const conflictRef = useRef(false);
  const stoppedRef = useRef(false);
  const pendingRef = useRef(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    editorRef.current = editor;
  }, [editor]);
  useEffect(() => {
    savedRef.current = saved;
  }, [saved]);

  const applyDraft = useCallback((draft: PageDraft, content: EditorState) => {
    const normalized = editorStateFromDraft(draft);
    savedRef.current = normalized;
    setSavedState(normalized);
    versionRef.current = draft.version;
    setVersionState(draft.version);

    if (sameContent(editorRef.current, content)) {
      editorRef.current = normalized;
      setEditorState(normalized);
    }
  }, []);

  const persist = useCallback(() => {
    if (!enabled || conflictRef.current || stoppedRef.current || pendingRef.current) {
      return;
    }

    const content = editorRef.current;
    if (content.title.trim() === "" || sameContent(content, savedRef.current)) {
      return;
    }

    pendingRef.current = true;
    mutation.mutate(
      {
        title: content.title,
        seo: content.seo,
        blocks: content.blocks,
        version: versionRef.current,
      },
      {
        onSuccess: (draft) => {
          applyDraft(draft, content);
          stoppedRef.current = false;
          setError(null);
        },
        onError: (cause) => {
          stoppedRef.current = true;
          if (cause instanceof ApiError && cause.code === "draft_conflict") {
            conflictRef.current = true;
            setConflictState(true);
            setError("The draft changed in another tab or save.");
            return;
          }
          setError(cause instanceof Error ? cause.message : "Could not save the draft.");
        },
        onSettled: () => {
          pendingRef.current = false;
        },
      },
    );
  }, [enabled, mutation, applyDraft]);

  useEffect(() => {
    if (
      !enabled ||
      conflict ||
      stoppedRef.current ||
      mutation.isPending ||
      sameContent(editor, saved)
    ) {
      return;
    }

    const timer = setTimeout(persist, 1200);
    timerRef.current = timer;

    return () => {
      clearTimeout(timer);
      if (timerRef.current === timer) {
        timerRef.current = null;
      }
    };
  }, [editor, saved, enabled, conflict, mutation.isPending, persist]);

  const setEditor = useCallback((next: EditorState) => {
    stoppedRef.current = false;
    editorRef.current = next;
    setEditorState(next);
  }, []);

  const saveNow = useCallback(() => {
    stoppedRef.current = false;
    if (timerRef.current) {
      clearTimeout(timerRef.current);
      timerRef.current = null;
    }
    persist();
  }, [persist]);

  const replaceWithDraft = useCallback((draft: PageDraft) => {
    const next = editorStateFromDraft(draft);
    editorRef.current = next;
    savedRef.current = next;
    versionRef.current = draft.version;
    conflictRef.current = false;
    setEditorState(next);
    setSavedState(next);
    setVersionState(draft.version);
    setConflictState(false);
    setError(null);
  }, []);

  const reload = useCallback((next: EditorState, nextVersion: number) => {
    editorRef.current = next;
    savedRef.current = next;
    versionRef.current = nextVersion;
    conflictRef.current = false;
    setEditorState(next);
    setSavedState(next);
    setVersionState(nextVersion);
    setConflictState(false);
    setError(null);
  }, []);

  const status: AutosaveStatus = conflict
    ? "conflict"
    : mutation.isPending
      ? "saving"
      : sameContent(editor, saved)
        ? "saved"
        : "dirty";

  return {
    editor,
    setEditor,
    version,
    status,
    conflict,
    error,
    saveNow,
    replaceWithDraft,
    reload,
    isSaving: mutation.isPending,
    isDirty: !sameContent(editor, saved),
  };
}
