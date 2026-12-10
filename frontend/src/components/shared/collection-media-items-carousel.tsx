import { useNavigate } from "react-router";

import { AssetImage } from "@/components/shared/asset-image";
import { Carousel, CarouselContent, CarouselItem } from "@/components/ui/carousel";

import { useMediaStore } from "@/lib/stores/global-store-media-store";

import type { MediaItem } from "@/types/media-and-posters/media-item-and-library";

export function CollectionMediaItemsCarousel({ mediaItems }: { mediaItems: MediaItem[] }) {
  const navigate = useNavigate();

  const { setMediaItem } = useMediaStore();

  const handleCardClick = (mediaItem: MediaItem) => {
    setMediaItem(mediaItem);
    //navigate(formatMediaItemUrl(mediaItem));
    navigate("/media-item/");
  };

  return (
    <Carousel
      opts={{
        align: "start",
        dragFree: true,
        slidesToScroll: "auto",
      }}
      className="w-full"
    >
      <CarouselContent>
        {mediaItems.map((mediaItem) => (
          <CarouselItem key={`${mediaItem.rating_key}`} onClick={() => handleCardClick(mediaItem)}>
            <p className="text-primary-dynamic text-sm text-center mt-1 mb-1 truncate">{mediaItem.title}</p>
            <AssetImage image={mediaItem} imageType="item" aspect="poster" className={`w-full`} />
            <AssetImage image={mediaItem} imageType="item" aspect="backdrop" className={`w-full`} />
          </CarouselItem>
        ))}
      </CarouselContent>
    </Carousel>
  );
}
