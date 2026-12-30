import { Suspense } from "react";

type Props = PageProps<"/products/[slug]">;

async function Product({ params }: Pick<Props, "params">) {
  const { slug } = await params;
  return <h1>Product: {slug}</h1>;
}

export default function ProductDetail({ params }: Props) {
  return (
    <Suspense fallback={<p>Loading...</p>}>
      <Product params={params} />
    </Suspense>
  );
}
