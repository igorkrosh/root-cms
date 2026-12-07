import TemplateEditor from "@/views/template-editor";

export default async function TemplateEditorPage({
  params,
}: {
  params: Promise<{ siteID: string; templateID: string }>;
}) {
  const { siteID, templateID } = await params;

  return (
    <TemplateEditor key={templateID} siteID={siteID} templateID={templateID} />
  );
}
