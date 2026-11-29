import { Suspense } from "react";
import { MenuDetail } from "@/components/menu-detail";

export default function MenuDetailPage({
  params,
}: PageProps<"/menu/[id]">) {
  return (
    <Suspense fallback={<main className="content-page"><p className="muted">Loading menu item...</p></main>}>
      <ResolvedMenuDetail params={params} />
    </Suspense>
  );
}

async function ResolvedMenuDetail({
  params,
}: {
  params: PageProps<"/menu/[id]">["params"];
}) {
  const { id } = await params;
  return <MenuDetail id={id} />;
}
