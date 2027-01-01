import { ReviewImages } from "@/features/reviews/ReviewImages";
import type { ReviewImage } from "@/lib/types";

/** The pictures of a review in a small row, so that the words and the buttons stay in sight. Each opens in full. */
export function SmallImages({ images }: { images: readonly ReviewImage[] }) {
  if (!images.length) return null;
  return (
    <div className="[&>ul]:flex [&>ul]:flex-wrap [&>ul>li]:size-24">
      <ReviewImages images={images} />
    </div>
  );
}
