import type { CollectionItem } from "@/app/collections/page";
import { formatDownloadSize } from "@/helper/format-download-size";
import { mediuxSetURL, useMediuxSiteLink } from "@/helper/mediux-links";
import { DownloadImageFileForCollectionItem } from "@/services/downloads/download-collection-image";
import { zodResolver } from "@hookform/resolvers/zod";
import { Download, LoaderIcon, User, X } from "lucide-react";
import { z } from "zod";

import { useEffect, useMemo, useRef, useState } from "react";
import React from "react";
import { useForm, useWatch } from "react-hook-form";
import { Link } from "react-router";

import { AssetImage } from "@/components/shared/asset-image";
import { type TaskStatus, sectionLabelClass } from "@/components/shared/download-modal";
import { DownloadProgressBar } from "@/components/shared/download-progress-bar";
import { FavoriteRankBadge } from "@/components/shared/favorite-rank-badge";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogOverlay,
  DialogPortal,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Form, FormField } from "@/components/ui/form";

import { cn } from "@/lib/cn";
import { log } from "@/lib/logger";
import { useUserPreferencesStore } from "@/lib/stores/global-user-preferences";

import type { CollectionItemImageFile, CollectionItemSetRef } from "@/types/media-and-posters/sets";
import {
  DOWNLOAD_COLLECTION_IMAGE_TYPE_OPTIONS,
  TYPE_DOWNLOAD_COLLECTION_IMAGE_TYPE_OPTIONS,
} from "@/types/ui-options";

export interface CollectionsDownloadModalProps {
  item: CollectionItem;
  set: CollectionItemSetRef;
  trigger?: React.ReactNode; // Opens the modal, a download icon when not given
}

const downloadSchema = z.object({
  poster: z.boolean(),
  backdrop: z.boolean(),
});

const CollectionsDownloadModal: React.FC<CollectionsDownloadModalProps> = ({ item, set, trigger }) => {
  const mediuxSiteLink = useMediuxSiteLink();
  const [isMounted, setIsMounted] = useState(false);

  // Cancel Button Text
  const [cancelButtonText, setCancelButtonText] = useState<string>("Cancel");

  // Download Button Text
  const [downloadButtonText, setDownloadButtonText] = useState<string>("Download");

  const [progress, setProgress] = useState<{
    poster_progress?: string;
    backdrop_progress?: string;
  }>({});

  const [errors, setErrors] = useState<{
    poster_error?: string;
    backdrop_error?: string;
  }>({});

  // User Preferences
  const { downloadDefaults } = useUserPreferencesStore();

  const posterImage = set.images.find((img) => img.type === "collection_poster") || null;
  const backdropImage = set.images.find((img) => img.type === "collection_backdrop") || null;

  const form = useForm({
    resolver: zodResolver(downloadSchema),
    defaultValues: {
      poster: downloadDefaults.includes("poster") && !!posterImage,
      backdrop: downloadDefaults.includes("backdrop") && !!backdropImage,
    },
  });

  // Reset form on mount
  useEffect(() => {
    form.reset({
      poster: downloadDefaults.includes("poster") && !!posterImage,
      backdrop: downloadDefaults.includes("backdrop") && !!backdropImage,
    });
  }, [form, downloadDefaults, posterImage, backdropImage]);

  const selectedValues = useWatch({ control: form.control });

  const numberOfImagesSelected = useMemo(() => {
    let count = 0;
    if (selectedValues.poster) count += 1;
    if (selectedValues.backdrop) count += 1;
    return count;
  }, [selectedValues.poster, selectedValues.backdrop]);

  const sizeOfImagesSelected = useMemo(() => {
    let size = 0;
    if (selectedValues.poster && posterImage) size += posterImage.file_size || 0;
    if (selectedValues.backdrop && backdropImage) size += backdropImage.file_size || 0;
    return formatDownloadSize(size);
  }, [selectedValues.poster, selectedValues.backdrop, posterImage, backdropImage]);

  // Function - Close Modal
  const handleClose = () => {
    form.reset();
    // Reset progress and errors
    setProgress({});
    setErrors({});
    resetProgressValues();
    progressDownloadRef.current = 0;
  };

  type ProgressValues = {
    value: number;
  };

  // Download Progress
  const [progressValues, setProgressValues] = useState<ProgressValues>({
    value: 0,
  });

  const progressRef = useRef(0);
  const progressIncrementRef = useRef(0);
  const progressDownloadRef = useRef(0);

  const updateProgressValue = (value: number) => {
    // Update the ref immediately
    progressRef.current = Math.min(value, 100);

    // Update the state
    setProgressValues((prev) => ({
      ...prev,
      value: progressRef.current,
    }));
  };

  const resetProgressValues = () => {
    progressRef.current = 0;
    progressIncrementRef.current = 0;
    progressDownloadRef.current = 0;
    setProgressValues({
      value: 0,
    });
  };

  const downloadImageFileAndApply = async (
    imageType: TYPE_DOWNLOAD_COLLECTION_IMAGE_TYPE_OPTIONS,
    collectionItem: CollectionItem,
    imageFile: CollectionItemImageFile
  ) => {
    let isDone = false;
    let interval: ReturnType<typeof setTimeout> | undefined;
    const imageLabel =
      DOWNLOAD_COLLECTION_IMAGE_TYPE_OPTIONS.find((opt) => opt.value === imageType)?.label || imageType;

    try {
      setProgress((prev) => ({
        ...prev,
        [`${imageType}_progress`]: `Downloading ${imageLabel}...`,
      }));

      const targetProgress = progressRef.current + progressIncrementRef.current;
      let currentProgress = progressRef.current;

      // Start progress animation
      interval = setInterval(() => {
        if (currentProgress < targetProgress && !isDone) {
          currentProgress += 1;
          updateProgressValue(currentProgress);
        }
      }, 50);

      const response = await DownloadImageFileForCollectionItem(
        imageType,
        collectionItem,
        imageFile,
        { id: set.id, title: set.title, type: set.type, creator: set.creator },
        set.collection_id
      );
      if (response.status === "error") {
        throw new Error(response.error?.message || `Unknown error downloading ${imageLabel}`);
      }

      // Mark as done and set progress to target
      isDone = true;
      clearInterval(interval);
      updateProgressValue(targetProgress);

      setProgress((prev) => ({
        ...prev,
        [`${imageType}_progress`]: `Downloaded ${imageLabel}`,
      }));
    } catch {
      isDone = true;
      if (interval) clearInterval(interval);
      setProgress((prev) => ({
        ...prev,
        [`${imageType}_progress`]: `Failed to download ${imageLabel}`,
      }));
      setErrors((prev) => ({
        ...prev,
        [`${imageType}_error`]: `Failed to download ${imageLabel}.`,
      }));
    } finally {
      updateProgressValue(progressRef.current + progressIncrementRef.current);
    }
  };

  const onSubmit = async (data: z.infer<typeof downloadSchema>) => {
    if (isMounted) return;

    if (!data.poster && !data.backdrop) {
      return;
    }

    setIsMounted(true);

    try {
      // Reset errors and progress
      setErrors({});
      setProgress({});
      resetProgressValues();
      progressDownloadRef.current = 0;

      log("INFO", "Collections Download Modal", "Debug Info", "Form submitted with data:", {
        data,
        item,
        set,
      });
      log("INFO", "Download Modal", "Debug Info", "Logging progress values:", progressValues);
      updateProgressValue(1);

      // Progress Increment Calculation
      const totalItemsToDownload = (data.poster && posterImage ? 1 : 0) + (data.backdrop && backdropImage ? 1 : 0);
      progressIncrementRef.current = 95 / (totalItemsToDownload * 2); // Multiply by 2 for start and end progress

      if (data.poster && posterImage) {
        await downloadImageFileAndApply(posterImage.type, item, posterImage);
      }

      if (data.backdrop && backdropImage) {
        await downloadImageFileAndApply(backdropImage.type, item, backdropImage);
      }

      updateProgressValue(100);
    } catch (error) {
      log("ERROR", "Collections Download Modal", "Debug Info", "Download Error:", error);
    } finally {
      setIsMounted(false);
      setDownloadButtonText("Download");
      setCancelButtonText("Close");
    }
  };

  const logInfoForPage = () => {
    log("INFO", "Collections Download Modal", "Debug Info", "Rendering with props:", {
      item,
      set,
      posterImage,
      backdropImage,
      downloadDefaults,
    });
  };

  // How each image's download went
  const statusOf = (text?: string): TaskStatus | undefined => {
    const lower = text?.toLowerCase() ?? "";
    if (lower.startsWith("downloading")) return "in-progress";
    if (lower.startsWith("downloaded")) return "completed";
    if (lower.startsWith("failed")) return "failed";
    return undefined;
  };

  const images = [
    posterImage && {
      name: "poster" as const,
      label: "Poster",
      image: posterImage,
      status: statusOf(progress.poster_progress),
    },
    backdropImage && {
      name: "backdrop" as const,
      label: "Backdrop",
      image: backdropImage,
      status: statusOf(progress.backdrop_progress),
    },
  ].filter((image) => !!image);

  return (
    <Dialog
      onOpenChange={(open) => {
        if (!open) {
          handleClose();
        }
      }}
    >
      <DialogTrigger asChild>
        {trigger ?? <Download className="h-5 w-5 sm:h-7 sm:w-7 cursor-pointer active:scale-95 hover:text-primary" />}
      </DialogTrigger>
      <DialogPortal>
        <DialogOverlay />
        <DialogContent className="z-50 max-h-[85vh] w-[calc(100vw-1rem)] overflow-x-hidden overflow-y-auto sm:max-w-[640px] [&>*]:min-w-0">
          <DialogHeader className="gap-1 text-left">
            <DialogTitle onClick={logInfoForPage} className="text-lg [overflow-wrap:anywhere]">
              {set.title}
            </DialogTitle>
            <DialogDescription asChild>
              <div className="flex min-w-0 items-center gap-1.5 text-[13px] text-muted-foreground">
                <Avatar className="h-[18px] w-[18px] shrink-0 rounded-full">
                  <AvatarImage src={`/api/images/mediux/avatar?username=${set.creator}`} />
                  <AvatarFallback>
                    <User className="h-3 w-3" />
                  </AvatarFallback>
                </Avatar>
                <Link to={`/creator/${set.creator}`} className="truncate text-foreground/90 hover:underline">
                  {set.creator}
                </Link>
                <FavoriteRankBadge username={set.creator} />
                <span aria-hidden="true">·</span>
                <Link
                  to={mediuxSetURL(mediuxSiteLink, set.type, set.id)}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="shrink-0 hover:text-[var(--primary-dynamic)]"
                >
                  Set {set.id}
                </Link>
                <span aria-hidden="true">·</span>
                <span className="truncate">{item.library_title}</span>
              </div>
            </DialogDescription>
          </DialogHeader>

          <Form {...form}>
            <form onSubmit={form.handleSubmit(onSubmit)} className="flex flex-col gap-3">
              {/* The collection's images, picked by clicking them, green when downloaded and red when failed */}
              <section className="flex flex-col gap-3 rounded-xl border border-border bg-secondary/30 p-4">
                <div className="flex flex-col">
                  <span className="font-semibold [overflow-wrap:anywhere]">{item.title}</span>
                  <span className="text-[13px] text-muted-foreground">Collection</span>
                </div>
                <span className={sectionLabelClass}>Collection images</span>
                <div
                  className={cn(
                    "grid items-start gap-3",
                    images.length > 1 ? "grid-cols-[3fr_8fr]" : "max-w-48 grid-cols-1"
                  )}
                >
                  {images.map(({ name, label, image, status }) => (
                    <FormField
                      key={name}
                      control={form.control}
                      name={name}
                      render={({ field }) => (
                        <button
                          type="button"
                          aria-pressed={field.value}
                          aria-label={label}
                          title={label}
                          className={cn(
                            "w-full overflow-hidden rounded-lg shadow-md shadow-black/30 ring-2 transition cursor-pointer",
                            status === "completed"
                              ? "ring-green-500"
                              : status === "failed"
                                ? "ring-red-500"
                                : field.value
                                  ? "ring-[var(--primary-dynamic)]"
                                  : "opacity-50 ring-transparent hover:opacity-75",
                            status === "in-progress" && "animate-pulse"
                          )}
                          onClick={() => field.onChange(!field.value)}
                        >
                          <AssetImage
                            image={image}
                            imageType="mediux"
                            aspect={name === "poster" ? "poster" : "backdrop"}
                            className="w-full"
                            frame={false}
                          />
                        </button>
                      )}
                    />
                  ))}
                </div>
              </section>

              {numberOfImagesSelected === 0 && (
                <div className="text-sm text-red-400">
                  No image types selected for download. Please select at least one image type to download.
                </div>
              )}

              {/* Progress */}
              {progressValues.value > 0 && (
                <DownloadProgressBar
                  value={progressValues.value}
                  label={[progress.poster_progress, progress.backdrop_progress].find((status) =>
                    status?.toLowerCase().startsWith("downloading")
                  )}
                  hasErrors={!!(errors.poster_error || errors.backdrop_error)}
                />
              )}

              {/* Errors */}
              {(errors.poster_error || errors.backdrop_error) && (
                <div className="flex flex-col gap-1 text-sm text-red-400">
                  {[errors.poster_error, errors.backdrop_error]
                    .filter((error) => !!error)
                    .map((error) => (
                      <p key={error} className="flex items-center gap-1.5">
                        <X className="h-4 w-4 shrink-0" />
                        {error}
                      </p>
                    ))}
                </div>
              )}

              {/* The count and size, on two lines on a phone, then the buttons */}
              <DialogFooter className="flex-row flex-wrap items-center gap-3 border-t border-border pt-4 sm:justify-between">
                {numberOfImagesSelected > 0 && (
                  <span className="flex flex-col text-xs leading-snug text-muted-foreground tabular-nums sm:flex-row sm:gap-1.5 sm:text-sm">
                    <span>
                      {numberOfImagesSelected} {numberOfImagesSelected === 1 ? "image" : "images"}
                    </span>
                    <span aria-hidden="true" className="hidden sm:inline">
                      ·
                    </span>
                    <span>~{sizeOfImagesSelected}</span>
                  </span>
                )}
                <div className="ml-auto flex gap-2">
                  <DialogClose asChild>
                    <Button variant="outline" className="cursor-pointer" onClick={() => handleClose()}>
                      {cancelButtonText}
                    </Button>
                  </DialogClose>
                  <Button
                    type="submit"
                    className="cursor-pointer"
                    disabled={isMounted || (!form.watch("poster") && !form.watch("backdrop"))}
                  >
                    {isMounted ? <LoaderIcon className="h-4 w-4 animate-spin" /> : <Download className="h-4 w-4" />}
                    {downloadButtonText}
                  </Button>
                </div>
              </DialogFooter>
            </form>
          </Form>
        </DialogContent>
      </DialogPortal>
    </Dialog>
  );
};

export default CollectionsDownloadModal;
