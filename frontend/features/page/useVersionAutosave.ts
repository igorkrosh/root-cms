"use client";

import { useCallback, useEffect, useRef, useState } from "react";

import { ApiError } from "@/shared/api/client";

import { useSaveVersion } from "./hooks";
import {
  editorStateFromVersion,
  sameContent,
  type EditorState,
  type PageVersion,
} from "./model";

export type AutosaveStatus = "saved" | "dirty" | "saving" | "conflict";

/**
 * Autosaves the editor into one version. A stale revision is a conflict and
 * never overwrites a newer save.
 */
export function useVersionAutosave({
  siteID,
  pageID,
  version,
  enabled,
}: {
  siteID: string;
  pageID: string;
  version: PageVersion;
  enabled: boolean;
}) {
  const mutation = useSaveVersion(siteID, pageID, version.id);
  const mutateRef = useRef(mutation.mutate);
  useEffect(() => {
    mutateRef.current = mutation.mutate;
  }, [mutation.mutate]);

  const initial = editorStateFromVersion(version);
  const [editor, setEditorState] = useState(initial);
  const [saved, setSavedState] = useState(initial);
  const [revision, setRevisionState] = useState(version.revision);
  const [conflict, setConflictState] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const editorRef = useRef(editor);
  const savedRef = useRef(saved);
  const revisionRef = useRef(revision);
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

  const applyVersion = useCallback((savedVersion: PageVersion, content: EditorState) => {
    const normalized = editorStateFromVersion(savedVersion);
    savedRef.current = normalized;
    setSavedState(normalized);
    revisionRef.current = savedVersion.revision;
    setRevisionState(savedVersion.revision);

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
    mutateRef.current(
      {
        name: content.name,
        title: content.title,
        seo: content.seo,
        blocks: content.blocks,
        revision: revisionRef.current,
      },
      {
        onSuccess: (savedVersion) => {
          applyVersion(savedVersion, content);
          stoppedRef.current = false;
          setError(null);
        },
        onError: (cause) => {
          stoppedRef.current = true;
          if (cause instanceof ApiError && cause.code === "version_conflict") {
            conflictRef.current = true;
            setConflictState(true);
            setError("The version changed in another tab or save.");
            return;
          }
          setError(cause instanceof Error ? cause.message : "Could not save the version.");
        },
        onSettled: () => {
          pendingRef.current = false;
        },
      },
    );
  }, [enabled, applyVersion]);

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

  const reload = useCallback((next: PageVersion) => {
    const content = editorStateFromVersion(next);
    editorRef.current = content;
    savedRef.current = content;
    revisionRef.current = next.revision;
    conflictRef.current = false;
    setEditorState(content);
    setSavedState(content);
    setRevisionState(next.revision);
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
    revision,
    status,
    conflict,
    error,
    saveNow,
    reload,
    isSaving: mutation.isPending,
    isDirty: !sameContent(editor, saved),
  };
}
