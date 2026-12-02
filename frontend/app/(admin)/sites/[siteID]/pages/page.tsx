import Pages from "@/views/pages";

export default async function PagesPage({
  params,
}: {
  params: Promise<{ siteID: string }>;
}) {
  const { siteID } = await params;

  return <Pages key={siteID} siteID={siteID} />;
}
