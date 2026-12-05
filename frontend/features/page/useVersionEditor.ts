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

export type SaveStatus = "saved" | "dirty" | "saving" | "conflict";

/**
 * Explicit-save editor for one version. Nothing is written while typing: save()
 * is the only write. A stale revision is a conflict and never overwrites a
 * newer save.
 */
export function useVersionEditor({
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
  const { mutate, isPending } = useSaveVersion(siteID, pageID, version.id);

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
  const pendingRef = useRef(false);
  const dirtyRef = useRef(false);

  const isDirty = !sameContent(editor, saved);

  useEffect(() => {
    editorRef.current = editor;
  }, [editor]);

  useEffect(() => {
    savedRef.current = saved;
  }, [saved]);

  useEffect(() => {
    dirtyRef.current = isDirty;
  }, [isDirty]);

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

  const save = useCallback(() => {
    if (!enabled || conflictRef.current || pendingRef.current) {
      return;
    }

    const content = editorRef.current;
    if (content.title.trim() === "" || sameContent(content, savedRef.current)) {
      return;
    }

    pendingRef.current = true;
    mutate(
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
          setError(null);
        },
        onError: (cause) => {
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
  }, [enabled, mutate, applyVersion]);

  const setEditor = useCallback((next: EditorState) => {
    editorRef.current = next;
    setEditorState(next);
  }, []);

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

  useEffect(() => {
    if (!enabled) {
      return;
    }

    function onKeyDown(event: KeyboardEvent) {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "s") {
        event.preventDefault();
        save();
      }
    }

    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [enabled, save]);

  useEffect(() => {
    if (!enabled) {
      return;
    }

    function onBeforeUnload(event: BeforeUnloadEvent) {
      if (!dirtyRef.current) {
        return;
      }
      event.preventDefault();
      event.returnValue = "";
    }

    window.addEventListener("beforeunload", onBeforeUnload);
    return () => window.removeEventListener("beforeunload", onBeforeUnload);
  }, [enabled]);

  const status: SaveStatus = conflict
    ? "conflict"
    : isPending
      ? "saving"
      : isDirty
        ? "dirty"
        : "saved";

  return {
    editor,
    setEditor,
    revision,
    status,
    conflict,
    error,
    save,
    reload,
    isSaving: isPending,
    isDirty,
  };
}
