import Site from "@/views/site";

export default async function SitePage({
  params,
}: {
  params: Promise<{ siteID: string }>;
}) {
  const { siteID } = await params;

  return <Site siteID={siteID} />;
}
