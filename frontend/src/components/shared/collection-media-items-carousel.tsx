import HomeMediaItemCard from "@/components/shared/media-item-card";
import { Carousel, CarouselContent, CarouselItem } from "@/components/ui/carousel";

import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

// CollectionMediaItemsCarousel is a collection's movies, as the Media Items page's cards
export function CollectionMediaItemsCarousel({ mediaItems }: { mediaItems: MediaItem[] }) {
  return (
    <Carousel
      opts={{
        align: "start",
        dragFree: true,
        slidesToScroll: "auto",
      }}
      className="w-full"
    >
      {/* Room above the cards, they lift on hover */}
      <CarouselContent className="pt-2">
        {mediaItems.map((mediaItem) => (
          <CarouselItem key={mediaItem.rating_key}>
            <HomeMediaItemCard item={mediaItem} />
          </CarouselItem>
        ))}
      </CarouselContent>
    </Carousel>
  );
}
