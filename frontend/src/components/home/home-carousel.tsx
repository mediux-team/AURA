"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";

import { useEffect, useState } from "react";

import { Button } from "@/components/ui/button";
import { Carousel, type CarouselApi, CarouselContent, CarouselItem } from "@/components/ui/carousel";

// The arrows beside a section's title that scroll its carousel
export function CarouselArrows({ api }: { api: CarouselApi | undefined }) {
  const [canScrollPrev, setCanScrollPrev] = useState(false);
  const [canScrollNext, setCanScrollNext] = useState(false);

  useEffect(() => {
    if (!api) return;
    const update = () => {
      setCanScrollPrev(api.canScrollPrev());
      setCanScrollNext(api.canScrollNext());
    };
    update();
    api.on("select", update).on("reInit", update).on("settle", update);
    return () => {
      api.off("select", update).off("reInit", update).off("settle", update);
    };
  }, [api]);

  return (
    <div className="hidden items-center gap-1 sm:flex">
      <Button
        variant="outline"
        size="icon"
        className="size-8 rounded-full"
        disabled={!canScrollPrev}
        onClick={() => api?.scrollPrev()}
      >
        <ChevronLeft />
        <span className="sr-only">Scroll back</span>
      </Button>
      <Button
        variant="outline"
        size="icon"
        className="size-8 rounded-full"
        disabled={!canScrollNext}
        onClick={() => api?.scrollNext()}
      >
        <ChevronRight />
        <span className="sr-only">Scroll on</span>
      </Button>
    </div>
  );
}

// The same carousel as the Media Item page's sets, dragged or scrolled sideways
export function HomeCarousel({ setApi, children }: { setApi: (api: CarouselApi) => void; children: React.ReactNode }) {
  return (
    <Carousel opts={{ align: "start", dragFree: true, slidesToScroll: "auto" }} setApi={setApi} className="w-full">
      <CarouselContent className="mb-0 pt-1 pb-2">{children}</CarouselContent>
    </Carousel>
  );
}

export { CarouselItem as HomeCarouselItem };
