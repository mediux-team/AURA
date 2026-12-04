"use client";

import { ChevronLeft, ChevronRight } from "lucide-react";

import { useEffect, useState } from "react";

import { useViewDensity } from "@/components/shared/view-density-context";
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

// As many posters across as the Media Items grid, for each view density
const ITEM_BASIS = {
  2: "basis-1/2 sm:basis-1/2 md:basis-1/3 lg:basis-1/4 xl:basis-1/5 2xl:basis-1/6 3xl:basis-1/7 3.5xl:basis-1/8 4xl:basis-1/9 4.5xl:basis-1/10 5xl:basis-1/12 5.5xl:basis-1/14 6xl:basis-1/16 6.5xl:basis-1/18 7xl:basis-1/20 8xl:basis-1/24",
  1: "basis-1/2 sm:basis-1/3 md:basis-1/4 lg:basis-1/5 xl:basis-1/6 2xl:basis-1/8 3xl:basis-1/9 3.5xl:basis-1/10 4xl:basis-1/12 4.5xl:basis-1/14 5xl:basis-1/16 5.5xl:basis-1/18 6xl:basis-1/20 6.5xl:basis-1/22 7xl:basis-1/24 8xl:basis-1/28",
  0: "basis-1/2 sm:basis-1/3 md:basis-1/5 lg:basis-1/6 xl:basis-1/8 2xl:basis-1/10 3xl:basis-1/12 3.5xl:basis-1/14 4xl:basis-1/16 4.5xl:basis-1/18 5xl:basis-1/20 5.5xl:basis-1/22 6xl:basis-1/24 6.5xl:basis-1/28 7xl:basis-1/32 8xl:basis-1/40",
};

// One card in a Home carousel
export function HomeCarouselItem({ children }: { children: React.ReactNode }) {
  const { densityStep } = useViewDensity();
  return <CarouselItem className={ITEM_BASIS[densityStep]}>{children}</CarouselItem>;
}
