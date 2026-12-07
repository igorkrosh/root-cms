import Templates from "@/views/templates";

export default async function TemplatesPage({
  params,
}: {
  params: Promise<{ siteID: string }>;
}) {
  const { siteID } = await params;

  return <Templates key={siteID} siteID={siteID} />;
}
