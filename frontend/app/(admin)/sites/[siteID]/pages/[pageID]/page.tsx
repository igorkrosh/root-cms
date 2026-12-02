import PageEditor from "@/views/page-editor";

export default async function PageEditorPage({
  params,
}: {
  params: Promise<{ siteID: string; pageID: string }>;
}) {
  const { siteID, pageID } = await params;

  return <PageEditor key={pageID} pageID={pageID} siteID={siteID} />;
}
