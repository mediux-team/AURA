## [1.0.11] - 2026-12-11

### Updated

- aura uses MediUX's fonts, Figtree and Geist Mono.
- The MediUX logo is MediUX's latest.
- Like the aura logo, the MediUX logo takes the page's colour.
- A media item's page takes its colour from its poster or backdrop with MediUX's BEAM colour engine, the same way MediUX colours its pages.
- When a media item's poster and backdrop are mostly grey or black, its page takes its colour from a smaller colourful part of them before trying MediUX's.
- When a media item's poster and backdrop have no colour to theme its page with, aura uses MediUX's accent colour for it.
- On New Sets, the title of a set for something not in your library opens its MediUX page with all its sets. The image still opens that exact set.
- The Auto Download and Auto Upgrade icons on Saved Sets and Saved Collections show a plain tooltip on hover instead of the purple popup, and clicking one explains it like the ? buttons in Settings.

### Fixed

- Fixed issue where opening "Only In" on the Statistics page made the page wider.
- Fixed issue where Select All in Bulk Edit on Saved Collections selected every saved collection instead of the ones on the page.
- Fixed issue where Bulk Edit on Saved Sets only ran on the sets picked on the page you were on, and Select All on Page cleared the sets picked on other pages.

---

## [1.0.10] - 2026-12-10

### Added

- Added a "No TMDB ID" filter on the Media Items page that shows the items aura skips for having no TMDB ID, with how to fix them on your media server.
- The Collection Item page links to the collection on TMDB and MediUX.
- The Collection Item page's media server logo opens the collection on your main media server.
- Collections aura creates get their description from the TMDB collection's overview on MediUX.
- Added "Update Collection Overview" to Bulk Edit on Saved Collections, which sets each collection's description on your media server to its TMDB collection's overview from MediUX.
- aura rebuilds damaged database indexes when it starts.
- aura warns in its log at startup when the database is on a network share or FUSE, like Unraid's /mnt/user, which can damage it, with how to move it to a local disk.

### Updated

- A Media Item or Collection with no sets on MediUX no longer shows an error. It links to its MediUX page, and for an item ignored until a set is available, says what happens when one is made.
- The Collection Item page has a new look to match the Media Item page, with set cards like the Media Item page's and the collection's movies shown as Media Items page cards.
- The Collection Item page orders sets like the Media Item page: saved sets, then your favorite creators by rank, then the sort you picked, with ties broken by date updated. Sorting by Creator is no longer reset when the page opens.
- The Statistics page always lists your main media server first under Media servers.
- The Statistics page's Over time graph starts just under your lowest number instead of at 0, so changes are easier to see, and the Library graph has room above its lines so they no longer look cut off.
- Testing the media server connection in Setup or Settings answers right away instead of trying 3 times over 10 seconds. aura still tries 3 times when it starts, in case the media server is starting too.

### Fixed

- Fixed issue where "Also in" on the Media Item page didn't switch to the other library when using Silo, so downloads were saved for the first library.
- Fixed issue where Setup's welcome said MediUX was required.
- Fixed issue where a media server connection that failed showed its error under Token without saying why. It now shows under URL with what to check, like a refused connection, or under Token when the media server rejected the token.
- Fixed issue where Setup asked for the Dashboard and the live updates before aura was set up, filling the browser console with errors.

---

## [1.0.9] - 2026-12-10

### Added

- aura checks its database for damage when it starts and writes the result to the logs, so you can share that log line instead of the database.

### Updated

- Updated the frontend dependencies to latest versions for better security and performance.

### Fixed

- Fixed issue where one damaged download made the Download Queue page error out. The queue now removes the damaged download and notes it in the logs.

---

## [1.0.8] - 2026-12-10

### Changed

- Saved Items pages further down the list load much faster, and saving sets is quicker.
- The web interface loads faster the first time you open it.

---

## [1.0.7] - 2026-12-10

### Added

- Saved Collections Bulk Edit can now turn Auto Download on or off, run a Force Autodownload Recheck, Force Redownload, and Upgrade to Favorite Creators, grouped like Saved Sets.
- Saved Collections menu has the Recheck, Redownload and Upgrade to Favorite Creators options, like Saved Sets.
- The Saved Items page remembers whether you were on Saved Sets or Saved Collections, on every device.
- Added the "Refresh" button to the Saved Items - Saved Collections tab.

### Changed

- Force Autodownload Recheck results on the Saved Sets page are now a compact panel you can filter by status, and they fit on phones better.
- The Saved Sets page is now called Saved Items, at /saved-items, as it has your saved sets and saved collections. Old /saved-sets links still work.
- aura serves its web interface itself instead of with Next.js. The Docker image is approximately 85% smaller (about 47 MB instead of 301 MB), and aura uses approximately 60% less memory (about 105 MB instead of 267 MB).
- Posters and other images in grids load a smaller copy sized for the screen, so pages with lots of images load faster.
- Saved Items pages further down the list load much faster, and saving sets is quicker.

### Fixed

- Fixed issue where a recheck that ended with a warning showed its status as "unknown".

---

## [1.0.6] - 2026-12-09

### Added

- Favorite Creators can have a different order for each image type, like one creator for posters and another for titlecards.
- The Silo plugin uses each image type's own Favorite Creators order, for refreshes and in the image picker.
- Drag a favorite creator to a new spot in the list, instead of only using the arrows.

### Fixed

- Fixed issue where connecting to MediUX during setup failed with "no such table: MediuxConnection" when upgrading from an older version.

---

## [1.0.5] - 2026-12-08

### Changed

- A media item's page shows your favorite creators' sets first, in the order you ranked them, then everyone else by the sort you picked. Ties go to the most downloaded set, then the newest.
- Collections to Create is more compact on phones, so more of the list fits on screen.

### Fixed

- Fixed issue where Discord notifications sent close together, like during a Download Queue run, failed with a rate limit error. aura now waits for Discord's rate limit and sends them again.

### Updated

- Updated the backend dependencies to latest versions for better security and performance.

---

## [1.0.4] - 2026-12-08

### Added

- The Download Modal for a collection set now has Apply to, to pick which collection on your media server gets its collection images. Auto Download keeps using the collection you picked.
- When a collection you have is missing some of its movies, like one without the first movie, the Download Modal picks it and adds the missing movies when you download a collection image. It says which movies it adds.
- Added Add to Collection to a movie's Actions, to add the movie to a collection you have for it that doesn't have it yet. No images are downloaded.
- The Collections page's Sort & Filter now has Saved, to show only the collections with saved collection images, or only the ones without.
- Added "Collections to Create" to the Collections page. It scans your movie libraries for collections that have sets on MediUX and at least 2 of their movies in a library, but no collection on your media server yet. Pick the ones you want and aura creates them in the background, with the poster and backdrop from your favorite creators when they have one.
- Saved Collections now has Bulk Edit, to delete many saved collections at once. Their images stay on your media server.

### Changed

- The Collections page stays in the menu when your media server has no collections, so you can still create them.
- Progress notifications, like Redownload saved sets, keep one size while the count changes, so the text doesn't jump. On phones they're shorter.
- Group downloads made together appear as one expandable row in the the Dashboard Recent Activity section.

### Fixed

- Fixed issue where a collection set's images could go to a bigger collection the movie is also in, like a franchise box set, instead of its own collection. When your media server only has the bigger collection, aura now offers to create the set's collection.
- Fixed issue where creating a collection, after deleting the one aura created before on your media server, showed an error even though the collection was created.
- Fixed issue where a collection's page didn't show your saved collection images first.

### Updated

- Updated the frontend dependencies to latest versions for better security and performance.

---

## [1.0.3] - 2026-12-08

### Added

- Added Rotating Search Hints to Settings > User Preferences > Display. Turn it off to show just Search in the search bar, instead of cycling through Media Items, Collections, Saved Sets and Creators.
- Favorite creators now have a small badge with their rank.
- New Sets on the Dashboard now shows Everything, every set made or updated on MediUX lately, newest first. Switch to Your Items for only the sets for your items, or turn on Favorites first to show favorite creators' sets first. Sets for items not in your library open on MediUX.
- See all on the Dashboard's New Sets opens a New Sets page with every set, filters for type, creator and items not in your library, and pages.

### Changed

- The console and docker logs now show each step of a job as soon as it finishes, on one readable line, instead of one large block when the job ends. Set `LOG_FORMAT=json` to print the log file's lines instead, or `NO_COLOR` to turn the colors off.
- Auto Download now writes each item to the Logs page as soon as it's checked, and the job's entry shows how many items failed or warned. Items with nothing to download only show at the Debug log level.
- Labels and tags that couldn't be added after a download, like when Sonarr or Radarr is down, now show as a warning instead of an error.
- Auto Download now warns when a saved set is no longer on MediUX, and says to remove it or pick another set.
- The Logs page is easier to read on phones. Each step shows its whole name and what it did on two lines, with shorter names inside steps that already say them, and only warnings and errors are labeled.

### Fixed

- Fixed issue where clearing the current log file on the Logs page could leave the file as large as before, filled with empty space where the old lines were.
- Fixed issue where the Plex Event Listener lost its connection about every 70 seconds while Plex was quiet, and missed refreshes while it reconnected. [#160](https://github.com/mediux-team/aura/issues/160)

---

## [1.0.2] - 2026-12-07

### Added

- Settings > MediUX now lists the creators you follow and hide on MediUX, once you're signed in.

### Changed

- Scheduled jobs, other than Backup Database, now start up to 15 minutes after their time. Each aura install starts them at a different few minutes past, so they don't all ask MediUX at the same moment. The Jobs page shows the real next run.
- Refresh MediUX Creators now runs once a day, at 11:00 PM before Auto Download, instead of every 12 hours, as MediUX asks. A schedule you changed yourself is kept.

### Fixed

- Fixed issue where aura kept trying to refresh a MediUX sign in that MediUX had stopped taking. aura now asks you to sign in again in Settings > MediUX.
- Fixed issue where aura told MediUX and other services it was version 1.0 on every request. It now sends its real version.
- Fixed issue where searching for creators in the search bar could leave out the creators with the most sets, and showed creators that were renamed or removed on MediUX until aura restarted.
- Fixed issue where creators renamed by the move to the new MediUX site kept their old username in aura, so favorite creators with old usernames were never picked for Auto Download or Upgrade Saved Sets, and their creator pages and avatars didn't load. aura now changes old usernames to the new ones in Favorite Creators, saved sets, saved collections and statistics, and again whenever a creator is renamed on MediUX.

---

## [1.0.1] - 2026-12-07

### Added

- Tap a season poster or title card in View Current Images on the Media Item page to view it nearly full size.
- Added a Retry All button next on the Download Queue's Failed tab. Each item's failed sets are retried together in one job. [#158](https://github.com/mediux-team/aura/issues/158)

### Fixed

- Fixed issue where a Plex movie replaced by another edition (for example Radarr upgrading to a Director's Cut) was treated as a new movie. Its saved sets now move to the new edition and their images are applied to it again.

---

## [1.0.0] - 2026-12-07

### Added

- Added new sign into MediUX option in Settings > MediUX, which allows users to sign into MediUX directly from aura. This will allow users to pull their favorite creators from MediUX (optional).
- Added option to pull TVDB IDs from TMDB. Requires the TMDB API token to be set in Settings > TMDB.
- Added a new job that reads MediUX's feed of updated sets and runs the AutoDownload check for the saved sets in it. It runs every hour by default, and can run every 2, 6 or 24 hours.
- Added primary color tinting to Download Modal to give it a more personalized feel based on the Media Item.
- Added a count of the downloads waiting in the Download Queue to the Queue icon in the navbar, next to the failed count.
- Automatically downloading images for a new item from favorite creators now fills in missing types. The best ranked set gets the Download Defaults it has, and the next sets only get the types it's missing.
- Added functionality for creating a collection for Plex Media Servers.
- Added functionality for creating a collection for Emby/Jellyfin Media Servers.
- Added functionality for creating a collection for Silo Media Servers.
- Added creating a collection when your main media server doesn't have it: from the Download Modal when you download a collection set's poster or backdrop, or from Create Collection in the Media Item page's Actions menu. New movies from the collection are added to it as they arrive.
- Added downloading a collection set's poster and backdrop from the Creator page, and creating the collection from there when your main media server doesn't have it. The Creator page's Add Collection button creates it without downloading any images.
- Added ETags in the database to speed up responses across restarts.
- Added Notify on New Sets to a saved item's Actions menu and the Saved Sets page's Bulk Edit, to be notified about each new set for it on MediUX. These items show a blue bell on the Media Items page and have their own filter. The Handle Temp Ignored Items job is now Check Items for New Sets.
- Added an optional External URL to each media server in Settings and onboarding. Links that open an item in your media server use it, for servers aura reaches on a Docker network.
- The Media Item page now shows the logo of each media server that has the item first, even without a rating, and each opens the item there.
- Added a Footer to Settings > Notifications, shown at the bottom of every notification. By default it has aura's version, the library and the date and time, and any part can be removed.
- Added Saved Collections. A collection's poster and backdrop are saved when you download them, show as Saved on their set, and Auto Download keeps them up to date. They're listed on the new Saved Collections tab of the Saved Sets page, and User Preferences has whether a new one has Auto Download on. Collections downloaded before are saved from your download statistics.
- Added a new Dashboard page.
- Added a Keep MediUX Signed In job, which refreshes the MediUX sign in every hour so it doesn't run out. It's only shown on the Jobs page, and only runs, while aura is signed in to MediUX.
- Added a Home Page option to Settings > User Preferences, to open aura on the Dashboard, Media Items, Collections, Saved Sets, Settings, Logs or Jobs. The aura logo goes there and clears the search bar.
- Clicking on the tab you currently are on in the navbar now clears its search and filters, like Media Items does.
- The Media Item page now shows the movie or show's logo in place of its title, when your main media server has one.

### Fixed

- Fixed issue where Remove 'Overlay' label 'Only on Poster Download' was not working properly. Now, when this option is enabled, the overlay label wiill be removed only if the set contains a poster image, and that image is being downloaded.
- Fixed issue where the Plex Event Listener kept adding the same saved images to the Download Queue after a Plex refresh (#157). Images aura applied in the last hour are no longer applied again, and a refresh now only skips the images a waiting Download Queue job already applies.
- Fixed issue where the Actions dropdown menu on the Media Item page was too sensitive on mobile, causing it to open when scrolling.
- Fixed issue where "Jump to Top" button was showing up above modal windows on mobile, making it easier to accidentally click it when scrolling.
- Fixed issue where Download Modal "Download" button was moving to next line on mobile after text changed to "Download Again".
- Fixed issue where a Silo item showed "Media item not found" after downloading an image to it, and its poster didn't load on the Saved Sets page until a refresh on the Home page. Silo can give an item a new ID when it refreshes it, and aura now finds the item by its new ID.
- Fixed issue where the poster on the Media Item page didn't change after a download with the Silo aura plugin on, until the page was refreshed. The poster now updates once Silo has the new image.
- Fixed issue where Silo showed images from the aura plugin as small 300px previews in its larger views. aura now gives the plugin the full size image and each image's real size.
- Fixed issue where a Silo refresh could download sets by two favorite creators for a new item, and the lower ranked set replaced images from the better one. A refresh now only offers each Download Defaults type from one set, and the aura plugin's Whole Set only adds the types no better ranked, saved or queued set has.
- Fixed issue where ignoring an item on the Media Item page and then moving to the next item with the arrows showed the next item as ignored too, until a refresh.
- Fixed issue where a download that applied no images sent a notification saying all 0 images were applied. It no longer sends a notification.
- Fixed issue where a retry while MediUX asked aura to slow down downloaded nothing and stopped retrying. Retries now wait until MediUX allows them.
- Fixed issue where rating an item on the Media Item page didn't show the new rating until the page was reloaded.
- Fixed issue where the Media Item Missing notification was sent again every time the Check for Media Item Changes job ran, and its link to MediUX didn't work.
- Fixed issue where the Download Modal counted Season Posters and Title Cards for seasons and episodes the Media Item doesn't have. The count is now only what can be downloaded, and a type with none to download is under Possible Future Types.
- Fixed issue where a Silo rating showed doubled on the Media Item page, like 12 instead of 6. Silo ratings can now have half stars.
- Fixed issue where Auto Download downloaded Silo episode titlecards again when TMDB or TVDB changed the episode's runtime. A Silo episode now only counts as changed when its file does.

### Updated

- Clicking Saved Sets, Collections or Queue in the navbar while on that page now clears its search and filters, like Media Items does.
- Test on a notification template now sends every variation of that notification, like a download that worked, one with warnings and one where images failed.
- Use the new MediUX API endpoint for fetching sets, titles, creators, collections, boxsets and images now.
- Saved images now keep their file extension when downloaded. This will allow aura to save as any type in the future.
- Sets are ranked by download count now as opposed to MediUX popularity.
- Plex refreshes of the same item now go into one Download Queue job, so the Simultaneous Downloads setting applies to them and they're easier to follow on the Download Queue page.
- The Media Item page now marks a set as saved, and updates its poster, when a download for the item finishes anywhere, like Silo using an image through the aura plugin.
- The save status on the Settings and Jobs pages now floats at the bottom of the screen, so it can be seen while scrolling, and shows "Saved" for a second after a change is saved.
- When a setting's save shows a notification with Undo, the save status no longer says Saved as well, so only one shows.
- Notifications in the app now show as small pills at the bottom of the screen, matching the save status, with their icon and title coloured by type.
- Notifications have been redesigned. Each source (Download Queue, Auto Download, Favorite Creators, Silo Plugin and Sonarr) now says what happened and why, and a failure lists the images that failed and whether aura will retry them.
- Discord notifications now use an embed: the title opens the set on MediUX, with links to the item's other sets and the creator
- Test notifications now use a real example and include its image.
- Default templates you haven't changed are updated automatically.
- Updated frontend dependencies to latest versions for better security and performance.
- Updated backend dependencies to latest versions for better security and performance.
- Updated the layout and default "Download Window" notification.
- Updated the layout and default "App Startup" notification.
- Updated the layout and default "Upgrades" notification.
- Updated the layout and default "Retry" notification.
- Updated the layout and default "Redownload" notification.
- Updated the layout and default "Add to Queue" notification. Downloads without a source, like the old Add to Queue or the API, now show as Download Window.
- Updated the layout and default "Auto Download" notification.
- Updated the layout and default "Auto Download from Favorite Creators" notification, called "Auto Download New Item" before.
- Updated the layout and default "New Sets Available for Ignored Item" notification.
- Updated the layout and default "New Sets Available for Saved Item" notification.
- Updated the layout and default "Item Missing from Media Server" notification, called "Check For Media Item Changes Job" before.
- Updated the layout and default "Silo Plugin" notification.
- Updated the layout and default "Sonarr Webhook" notification, called "Sonarr Notification" before.
- Updated progress bar on all pages to live in toast.
- Downloading a collection's poster or backdrop now sends a notification, like other downloads.
- Failed downloads are now retried after 10 minutes, 2 hours and 6 hours, instead of 5 minutes, 30 minutes and 2 hours.

### Removed

- Removed the manual import process as that no longer works with the new MediUX API.
- Removed the MediUX token from the config as it is no longer needed with the new MediUX API.

---

## [0.9.125] - 2026-11-17

### Added

- Added option to set "Download Defaults" for per library, so you can have different default image types for each.

### Fixed

- Fixed issue where text was cut off on the Jobs page (on mobile).

### Updated

- Moved "Waiting" count to outside first Download Queue card, so it is always visible.
- Updated Settings page with new UI.
- Moved "Simultaneous Downloads" from the MediUX settings to User Preferences, as it is how aura handles downloads. Your current value is kept.
- Updated Docs with new information.

---

## [0.9.124] - 2026-11-16

### Added

- Added check to see if user has any Collections, if not, hide the Collections page from the Navbar and the Search Bar results.

### Updated

- Updated Search Bar on mobile to have same changing placeholder text as desktop, cycling through keywords.
- Updated Jobs page with new UI.
- Updated the look of the "Jump to Top" and "Refresh" buttons on every page.
- Updated the look of Pagination on every page.
- Updated Creator Page to change primary color based on the Creator's avatar image.

---

## [0.9.123] - 2026-11-16

### Added

- Added caching to the MediUX profile avatar images, so they don't need to be downloaded every time the page is loaded.

### Fixed

- Fixed issue where the Upgrade set option was slow. Now we get the Media Item sets instead of the Creator's sets for smaller batches.

### Updated

- Updated the frontend dependencies to latest versions for better security and performance.
- Updated App Footer with new UI.
- Updated Changelog Page with new UI.
- Updated Changelog Release Notes with new UI.
- Updated Navbar with new UI.
- Updated Search Bar with changing placeholder text that cycles through keywords.

---

## [0.9.122] - 2026-11-14

### Added

- Added Upgrade Available, Missing Image Types and Updated Since Downloaded filters to a Creator's page.
- Added a Hide Already Saved option to the Download Modal for Box Sets, so only the items not already saved from the Creator are shown and downloaded.
- Added a link to the Media Item page from the item titles in the Download Modal.
- Added a Following and Hidden on MediUX badge to a Creator's page, next to their Favorite Creator rank.
- Added logic to process multiple Auto Download jobs at the same time.
- Added logic to live events as one per page.
- Added logic to close live events when the page is changed.
- Added Search Bar filtering to the Download Queue and Logs pages.
- Added Cmd/Ctrl+K and / shortcuts to focus the Search Bar.
- Added saving the Search Bar result types, so they're the same on every device.
- Added a star for Favorite Creators and a heart for creators followed on MediUX in the Search Bar results.
- Added quick filters to the Logs page for Errors, Warnings, Requests and Background Tasks, with how many there are of each.
- Added Hide Page Loads to the Logs page, on by default, to hide the requests that only loaded a page.
- Added live updates to the Logs page, new entries show up as they happen.

### Fixed

- Fixed issue where Download Modal should cut off the Title and Year for a Media Item if there was a set downloaded already (on mobile).
- Fixed issue where on a Creator’s page showed TMDB IDs instead of Titles in “Missing from Library”.
- Fixed issue where Upgrade to Favorite Creator would not download if a Collection was available for the Media Item.
- Fixed issue where the Download Modal would not auto select the Possible Future Image Types from Download Defaults.
- Fixed issue where the In Database filter on a Creator's page didn't show sets for items saved with another of the Creator's sets.
- Fixed issue where the Not in Database filter on a Creator's page showed sets that only had items missing from the library.
- Fixed issue where the In Database (Other Creators) filter on a Creator's page didn't match the Creator's name if the capitalization was different.
- Fixed issue where the Plex Web Socket Listener would override the Download Queue item due to race condition.
- Fixed issue where the "Search" text was cut off in the Search Bar on mobile.
- Fixed issue where Collections never showed in the Search Bar results.
- Fixed issue where making another media server the main one failed behind a proxy like Cloudflare, because the switch took longer than the proxy would wait.

### Updated

- Updated the Creator's page with new UI.
- Updated the Creator's page to open the last used library, or the one with the most sets.
- Updated the Box Sets on a Creator's page to show a strip of the posters.
- Updated the Search Bar and its results with new UI.
- Updated the Logs page with new UI: one row per entry grouped by the hour, and each step's timing when an entry is opened.
- Updated Clear Today's Logs to ask before clearing.
- Updated the Sort & Filter windows on every page with new UI: a side panel (a sheet from the bottom on mobile) where changes apply straight away, and the filters that are on show at the top.
- Updated the Creator's page link from /user/ to /creator/. Old links still work.
- Updated "MediUX Users" to "MediUX Creators" in the search bar, filters and the Refresh MediUX Creators job.
- Updated "Show Hidden Users" to "Show Hidden Creators", and the "User Name" sort to "Creator".

---

## [0.9.121] - 2026-11-13

### Added

- Added links to the set page from the set ID, and to the media item page from failed downloads.

### Fixed

- Fixed issue where the Jobs page showed the wrong next and last run times when the browser wasn't in the server's timezone.
- Dates are now all shown the same way, in the server's timezone.
- Fixed issue where a set showed as downloaded when all of its images failed, and Auto Download didn't try failed images again after the file, season or episode changed.
- Fixed the Download Queue page loading slowly when a lot of items were in the queue, like after a Plex refresh.
- Fixed the set page showing the last set opened instead of the one in the link, and not loading the set's latest images.
- Fixed issue where Sets page would sometimes showing a blurry backdrop.

### Updated

- Updated the logos on the Media Item Ratings component.
- Updated the Download Modal with new UI.
- Updated the Home Page with new UI for the Media Item cards.
- Updated the Collections Page with new UI for the Collection cards.
- Updated the Media Item page with new UI.
- Updated the Saved Sets Page with new UI for the Saved Set cards.
- Updated the Download Queue Page with new UI for the Download Queue cards.

---

## [0.9.120] - 2026-11-11

### Added

- Added a badge to each Download Queue item showing what added it, and a filter by source.
- Added a `{{Source}}` variable to the Download Queue notification, with what added the set, like Download window or Retry.

### Fixed

- Fixed issue where Auto Download would fail with "Media Item not found in cache" for Plex items that list more than one TMDB ID. #155
- Fixed issue where images that failed to download were saved as downloaded, so they were never tried again.
- Fixed issue where Auto Download couldn't add new collection items for Emby, Jellyfin and Silo.
- Fixed issue where a Plex refresh applied the saved sets of another edition of the movie.
- Fixed issue where Auto Download would download season posters or the special season poster when only the other one was selected.
- Fixed issue where Auto Download would download the same images twice for Silo items in more than one library.

### Updated

- The download window now downloads through the Download Queue, before the downloads aura starts by itself. You can close the window and the downloads keep going.
- Redownload on the Saved Sets page now downloads the set's latest images from MediUX.
- Auto Download, the Sonarr webhook and Plex refreshes now download through the Download Queue, with only the images that changed, and one notification per set listing why each image was downloaded.
- Retrying a failed download now gets the set's latest images from MediUX, and only downloads the images that failed.
- Dates in Auto Download notifications are now shown in the server's timezone.
- Added a new Remove icon for the Changelog
- The Download Queue shows how many images are left for each set, and you can open it to see each image’s progress. Sets downloading show side by side on desktop.
- Updated frontend dependencies to latest versions for better security and performance.
- Updated backend dependencies to latest versions for better security and performance.

### Removed

- Removed the Add to Queue option and the Add to Queue by Default preference, as every download goes through the Download Queue now.

---

## [0.9.119] - 2026-10-27

### Fixed

- Fixed issue where Auto Download would redownload images for Silo items in more than one library, because the item was saved with another library's file.
- Fixed issue where some database cleanup didn't run when items were removed.

---

## [0.9.118] - 2026-10-25

### Added

- Added option to move Download Queue item to the top of the queue.
- Added new "..." Menu for Download Queue items and Failed Queue items for better UI/UX.
- Downloads are faster now, added new preference in MediUX settings for number of simultaneous downloads.

### Fixed

- Fixed issue where clearing the Download Queue would not stop the in-progess downloads.
- Fixed issue where Logs Page didn't properly show some routes.

### Updated

- Updated frontend dependencies to latest versions for better security and performance.
- Updated backend dependencies to latest versions for better security and performance.

---

## [0.9.117] - 2026-10-24

### Added

- Added new Statistics Page to show users how libraries have grown and how aura has shaped them.

---

## [0.9.116] - 2026-10-24

### Added

- Added Auto Upgrade by Default to User Preferences, to choose whether Auto Upgrade is checked when you download a set.

### Fixed

- Fixed issue where aura "Automatic Upgrade" would select all Download Default types for the Favorite Creator, even when they didn't exist. Now upgrading to favorite creators only takes the image types the favorite creator has, and keeps the rest from your saved set. Types a favorite creator adds later are picked up on the next upgrade.
- Fixed issue where errors would appear for Sonarr tags for some shows.
- Fixed issue where setup was not saving the media server after the media servers were removed, which sent aura back to setup on the next restart.

---

## [0.9.115] - 2026-10-22

### Added

- Added option to have "Auto Add New Collection Items" checked by default in the Download Modal for better user experience.
- Added option to download Collection Poster and Backdrop from Media Item page when applicable.
- Added option to have multiple OIDC redirect URLs.
- Added option to remove password login but still have OIDC login.
- Added PKCE to OIDC.

### Fixed

- Fixed aura crashing while applying images to Emby.

### Updated

- Updated frontend dependencies to latest versions for better security and performance.

---

## [0.9.114] - 2026-10-21

### Updated

- Updated the [docs](https://mediux-team.github.io/aura/) site with a new look

### Fixed

- Fixed wrong info on Sonarr & Radarr Settings page.

---

## [0.9.113] - 2026-10-21

### Fixed

- Fixed aura opening the setup page on startup when the media server was still starting, for example when it starts in the same Docker Compose file. aura now waits up to 5 minutes for the media server and MediUX to be reachable.
- Fixed Jellyfin and Emby connection checks being logged with the wrong names

---

## [0.9.112] - 2026-10-21

### Fixed

- Fixed adding a new notification provider (Discord, Pushover, Gotify or Webhook) failing to save with "unknown field enabled"

### Updated

- Updated frontend dependencies to latest versions for better security and performance.

---

## [0.9.111] - 2026-10-20

### Added

- Added a Debug Bundle download for easier debugging of issues. It downloads a zip with the version and media server details, a redacted config.yaml and the redacted log files.
- Added the build number, commit and build date to the footer and the Change Log page.

### Fixed

- Fixed Jellyfin/Emby specials being saved as regular season episodes when "Display Specials within seasons" is enabled, which caused false Episode Changed autodownloads.
- Fixed a Plex, Emby or Jellyfin item without media info failing the whole library or show refresh

---

## [0.9.110] - 2026-10-19

### Added

- Added pagination to the Download Queue and Failed tabs.
- Added new option to "Automatically Upgrade Sets", which replaces a saved set with a higher-ranked favorite creator set when available.
- Added new option to turn off "Automatic Upgrade" in the Download Modal.
- Added new database saving for every page filter/sort setting so that it's the same for every browser and on every device. (Thanks to [mattsigal](https://github.com/mattsigal) for the [PR](https://github.com/mediux-team/aura/pull/152)!)

### Fixed

- Fixed issue where Movie sets added to the Download Queue from the Favorite creators had all image types instead of just Poster and Backdrop.

### UI Tweaks

- Settings sections now have the same padding and layout, and notification templates use the same + button to add variables as the image file names.

---

## [0.9.109] - 2026-10-18

### Breaking Changes

- Settings are now stored in the aura database instead of `config.yaml`. On first start, an existing `config.yaml` is imported automatically and renamed to `config.yaml.imported`. After that, a new `config.yaml` is ignored unless `AURA_IMPORT_CONFIG=true` is set.
- `Database.Path` in `config.yaml` is replaced by the `DATABASE_PATH` environment variable. A custom path from an existing `config.yaml` is still used, but set `DATABASE_PATH` to the same value going forward.
- When aura needs to be set up and no login is configured (e.g. a fresh install), the setup page asks for a setup code, which aura prints in its logs on startup. If a login is configured, setup requires logging in instead.
- Search now requires a login when authentication is enabled.
- Port `8888` no longer needs to be mapped. The web interface port (`3000`) also serves the API, the Sonarr webhook and the API docs (`/swagger/index.html`).

### Added

- Added support for configuring multiple Media Servers at once. This will allow user to have one Main Media Server and multiple Secondary Media Servers. The Main Media Server is used for the Home Page, Saved Sets, and Download Queue. The Secondary Media Servers have new images applied to them to maintain consistency across all media servers.
- Added support for Silo Media Server
- Added support for saving local images for Jellyfin/Emby/Silo users.
- Added option to have "Add to Queue" checked by default in the Download Modal for better user experience.
- Settings now save automatically as you change them. Anything that needs to be tested gives an option to "Test And Save".
- Changes to Jobs page are saved automatically as you change them.
- Added an Undo option after a setting is saved to quickly revert to the previous value if needed.
- Added all settings to the Search bar, so you can quickly find and change a setting without having to navigate through the Settings page.
- Added Export and Import Configuration in Settings > Advanced, to back up or restore your configuration.
- User Preferences are now saved in aura, so they are the same in every browser and on every device.
- Added option to "Add to Database Only" as a saved user preference.
- Added the `AURA_DISABLE_AUTH` environment variable to turn off authentication if you get locked out due to forgotten password or misconfigured OIDC settings.
- Added the `DATABASE_PATH` environment variable to set a custom path for the database file.
- Added the `AURA_IMPORT_CONFIG` environment variable to import an existing `config.yaml` on startup, even if a database already exists.
- During setup, the Media Server libraries are loaded automatically once the connection works.
- Added Keep Old Logs (days) and Keep Old Logs (files) to Settings > Logging, to choose how long and how many old log files are kept.
- Added the previously hidden settings to the Settings page.
- Added a Docker health check, so Docker, Unraid and Portainer show whether aura is healthy. `/api/health` now also reports whether aura is starting or in setup, and whether its database can be read.
- Added daily database backups, which keep the last 7 copies in `/config/backups`. Change how many are kept, see the backups and back up now in Settings > Backups, and change the schedule on the Jobs page.
- Added Favorite Creators to Settings > User Preferences. Creators you follow on MediUX are added automatically and marked as Following.
- Added option to "Automatically Download Images for New Items". When a new item is added to the your Main Media Server, the best set from your Favorite Creators is added to the Download Queue with your Download Defaults. Sets are picked by creator rank, then by MediUX popularity. "Run for All Items" does the same for every item without a saved set.
- Added the "Auto Download New Item" notification template, sent when a set is added to the Download Queue for a new item.
- Added a "Check for New Media Items" job, which adds new items from the Main Media Server to aura every 10 minutes, without a full refresh.
- Added support for Silo collections on the Collections page.
- Added refresh progress to the Home, User, Collections and Saved Sets pages, similar to the Download Queue progress. It only shows when a refresh takes longer than a moment.
- Added a load time badge to the Home and User pages in Debug Mode, showing how long the page took to load and how much data it downloaded.
- Added option to restore notifications to their default templates in Settings > Notifications.
- Added option to retry failed downloads in the Download Queue, which will re-add them to the queue with the same settings as before.
- Added failed download count to the Navbar so you can see at a glance if any downloads failed.
- Added option to export a redacted version of the config file. This is helpful for sharing your config file without exposing sensitive information like tokens, passwords and API keys.
- Added automatic retry (up to 3 times) for failed download queue items. First retry is after 5 minutes, second retry is after 30 minutes, and third retry is after 2 hours. After that, the item is marked as failed and will need to be retried manually.
- Added option to customize the naming convention for downloaded images. This will allow you to not only save your files in a specific location or along side your media files, but also to customize the actual name the images end up with.

### UI Tweaks

- Added the media server logos to the Media Server type list, and the MediUX logo to the Settings and setup sections.
- Redesigned the Settings page.
- Redesigned the Onboarding page.
- Redesigned the Jobs page.
- The Saved Sets page now explains how to save a set when nothing is saved yet, and hides the filters, view options and Bulk Edit until there are sets.
- While aura is starting, and during setup, the navbar is hidden to avoid confusion.
- Sets added to the download queue are as saved in the database on the Home Page. If they fail to be saved, a refresh is required.
- CHANGELOG page now shows `inline` code blocks correctly for better readability.
- The Home and User pages are now filtered, searched, sorted and paged by aura backend instead of the browser, so large libraries load faster. The browser no longer keeps its own copy of the libraries.
- The previous and next arrows on a media item, and the same item in other libraries, now come from aura backend.
- The Refresh button is now always on the right of the floating buttons, with Jump to Top on its left.
- Progress bar text is shortened on mobile so it is no longer cut off.
- The startup page now fits on mobile screens.
- The Sonarr & Radarr settings no longer squeeze the title against the type dropdown on mobile.
- Search results show sooner after typing stops.
- The Download Queue History tab is now the Failed tab and only shows downloads with warnings or errors.
- Redesigned the Download Queue cards to match the Saved Sets cards.

### Fixed

- Fixed issue where OIDC login would not work properly in some cases.
- Fixed invalid blurhash errors when loading images.
- Fixed "database is locked" errors that left download jobs stuck and dropped download history. The database now uses WAL mode, so `AURA.db-wal` and `AURA.db-shm` files will appear next to `AURA.db`. (Thanks to [Artic0din](https://github.com/Artic0din) for the PR!)
- Fixed not being able to type a comma in the OIDC Allowed Emails and Allowed Domains fields.
- Fixed passwords, tokens and other secrets being written to the logs and shown in the browser.
- Fixed the Emby/Jellyfin User ID not updating when the media server token changed.
- Fixed the Silo Profile ID not updating when the media server token changed.
- Fixed aura not shutting down cleanly when its Docker container is stopped.
- Fixed issue where Jellyfin/Emby servers were not updating the cache. (Thanks to [mattsigal](https://github.com/mattsigal) for the PR!)
- Fixed the MediUX Popularity sort on the media item page. Popularity is a rank where 1 is the most popular, and sets that aren't ranked yet are sorted last, newest first.
- Fixed an item being fetched twice when loading a library that has an item without a TMDB ID.
- Fixed seasons not loading for Jellyfin/Emby servers behind a URL subpath.
- Fixed caching MediUX images slowing down browsing. Images are now cached in the background.
- Fixed the media item page's set sorting and filters resetting after opening a collection.
- Fixed the home screen icon missing when aura is added to an iPhone home screen from a page other than Home.
- Fixed sets downloaded automatically, like those from favorite creators, showing "Never" as their Last Downloaded date.
- Fixed the Download Queue page showing nothing after one item finished, even when other items were still waiting.
- Fixed the Saved Sets Date Downloaded sort showing some items in the wrong order.

### Updated

- Updated backend dependencies to latest versions for better security and performance.
- Updated frontend dependencies to latest versions for better security and performance.
- Libraries now load faster from the Media Server, and are loaded from the aura database on startup so pages are ready sooner.
- Your MediUX follow list is now cached for 5 minutes.
- The "Claim Next Download Queue Job" log line is no longer repeated while the Download Queue is empty.

---

## [0.9.108] - 2026-09-17

### Fixed

- Fixed the frontend server only listening on the IP address of one attached Docker network instead of all interfaces.

---

## [0.9.107] - 2026-09-11

### Added

- Added new functionality to allow users to schedule Jobs at any interval they want using cron expressions. (Thanks to [mattsigil](https://github.com/mattsigal) for the PR!)

---

## [0.9.106] - 2026-08-28

### Fixed

- [#147](https://github.com/mediux-team/aura/issues/147) Fixed issue where MediUX avatar images that did not exist for a user would return a 200 response with no image data. Now, if the avatar image does not exist, it will return a 404 response with an error message in the response body.

---

## [0.9.105] - 2026-08-26

### Breaking

- The new Download Queue system will no longer look into the download-queue folder for items. If you have any items in the download-queue folder, please delete them and re-add them to the new Download Queue system.

### Added

- Updated Download Queue page to work with new queueing system. This includes history for downloads with warnings or errors. As a part of this update, the download queue is now won't rerun items in the queue if they take longer than 1 minute to complete as its not cron based.

---

## [0.9.104] - 2026-08-21

### Added

- Added new Bulk Edit options for Enabling and Disabling Auto-Download for multiple Saved Sets at once.
- Organized the Bulk Edit options into a groups for better user experience.
- Added new download option for Media Items that are present in multiple libraries. This will allow you to download images for the same Media Item in multiple libraries at once instead of having to download them separately for each library.

### Fixed

- Fixed padding with Table View on Saved Sets page.
- Fixed styling with Table View on Saved Sets page.
- Fixed issue where Media Items with a Edition tag would keep throwing "Check For Media Item Changes Job" notifications.

---

## [0.9.103] - 2026-08-14

### Fixed

- Fixed issue where MediUX downloads for image types other than jpeg were not being saved correctly. This was due to a bug in the backend where the file extension was not being set correctly for non-jpeg image types. This has been fixed by ensuring that the correct file extension is used when saving images from MediUX.

---

## [0.9.102] - 2026-08-13

### Breaking

- Since this is an overhaul of how authentication is handled, there are some breaking changes to the API routes. Please review the swagger docs for the new API routes and authentication methods. The new authentication methods include OIDC (Single Sign-On) and API Key authentication. Please update your configuration accordingly.

### Added

- Added support for multiple Editions of the same Movie/Show in Plex (e.g. Color vs. Black & White) — each Edition is now tracked, saved, and displayed separately instead of overwriting the other.
- Added support for logging in via OIDC (Single Sign-On) in addition to the existing password login, with optional email/domain allowlisting.
- Added a global API key for programmatic access.

### Fixed

- Fixed issue where Changelog would appear on every page visit when cookies were cleared. Now, the Changelog will only appear if a previous version is detected in the cookies and it is different from the current version. This will prevent the Changelog from appearing on every page visit when cookies are cleared.

---

## [0.9.101] - 2026-08-08

### Added

- Added new Authorization header for Jellyfin media servers. This is to fix an issue where some Jellyfin servers were not accepting the X-Emby-Token header for authentication. Now, if the media server type is set to Jellyfin, it will use the new Authorization header as well. (Thanks to [degradedcode](https://github.com/degradedcode) for the PR!)
- Added new Accordion component to the Changelog page to allow for better organization of the changelog entries. This will allow users to expand/collapse each version's changes for better readability.

### Fixed

- [#142](https://github.com/mediux-team/aura/issues/142) Fixed issue where user page sometimes crashes when viewing or filtering Movie Sets.
- [#138](https://github.com/mediux-team/aura/issues/138) Fixed issue where the navigation dropdown menu would sometimes only show "Logs" and "Jobs" after login or logout, hiding "Saved Sets", "Collections", "Download Queue", "Settings", and "View Density" until the page was refreshed multiple times.

---

## [0.9.100] - 2026-04-01

### Fixed

- Fixed issue where Save Image Locally option was not getting correct Season/Episode number when episode number was greater than 99.

---

## [0.9.99] - 2026-03-31

### Added

- Added option for users to ignore a Media Item until new sets are available for it. This is to help with items that have sets that you are not interested in downloading, but you still want to keep track of when new sets become available for it.
- Added more logging for the Autodownload process to help diagnose issues with it not working properly for some sets.
- Added support for multiple paths for library sections.

### Fixed

- Fixed issue where Shows with 0 sets would cause a panic error on the Media Item page.
- Fixed issue where items with more than 1 set would not get correct information from MediUX, causing them to not show up in the UI properly.
- Fixed issue where getting Library Section Options for the Settings page would fail after the onbaording process was completed.

---

## [0.9.98] - 2026-03-28

### Added

- Added new MediUX endpoint to fetch items with sets for more accurate results.
- Added set creator to Download Queue entries for better tracking of where sets are coming from.

### Fixed

- Fixed issue where multiple sets being sent to Download Queue at the same time would cause some sets to be missed.
- Fixed issue where User page would not properly update when selecting different library sections that don't have any sets available for them.
- Fixed issue where Show Sets that were empty would throw an error (different than handling of movie sets).

---

## [0.9.97] - 2026-03-24

### Fixed

- Fixed issue where Plex WebSocket client would not properly stop when changed from the Settings Page.
- Fixed issue where migration v1 to v2 was taking too long.
- Fixed panic error if Plex Server returned a non-200 response.
- Fixed issue where user could not delete items from the download queue.

---

## [0.9.96] - 2026-03-22

### Fixed

- Fixed issue where duplicate Media Items were showing on the Home Page.
- Fixed issue where Rate Media Item modal would not show the current user rating for the media item properly.
- Fixed issue where "Clear All Filters" button on Saved Sets page would not clear the "On Server" filter.

---

## [0.9.95] - 2026-03-20

### Added

- Added support for Auto Download for movies.
- [#131](https://github.com/mediux-team/aura/issues/131) Added support for downloading future movies that are added to a collection.
- Added fallback to "Original Title" for Plex items when Title is empty.
- [#130](https://github.com/mediux-team/aura/issues/130) Added support for future image types per set. This allows you to select any image type to be automatically downloaded if they are ever added to a set.

### Fixed

- [#136](https://github.com/mediux-team/aura/issues/136) Fixed issue where "Future Updates Only" was still applying Labels/Tags for items that were added to the database.
- [#135](https://github.com/mediux-team/aura/issues/135) Fixed issue where if Title is blank, it would cause issues with displaying the media item in the UI.
- Fixed issue where Sonarr/Radarr items would switch to monitored when they were updated from the Sonarr/Radarr Apply Tags feature.
- Fixed issue where image count was showing up as multiple even though there was only one image in the set for that item.

### UI Tweaks

- Made the Saved Sets page bulk edit mode more visually distinct by adding a border to selected items and changing the cursor to default when hovering over non-selected items.

---

## [0.9.94] - 2026-03-18

### Added

- Added new "On Server" filter option on the Saved Sets page to allow filtering of sets based on whether the media item exists on the media server. This required a new database field to track whether the media item exists on the media server, which is updated during the fetching of media items from the media server and during the check for media item changes job.

---

## [0.9.93] - 2026-03-17

### Added

- New floating "Edit" and "Save" buttons for the Settings Page to replace the previous Edit button that was hard to notice.
- Changed input for Notification message to Textarea to allow for better formatting of messages.
- Added support for HTML in Pushover notifications to allow for better formatting of messages.

### Fixed

- Fixed issue where Jellyfin/Emby Mixed library type would not show up on list of options during onboarding/settings.
- Fixed issue where enabling "Remove Overlay Label" for Plex would not be detected properly during saving.
- Fixed issue on Download Queue page where error would showup if no Sets were available.
- Fixed issue where Current Images for Shows were not showing up in order.
- Fixed issue where default notification template had a bad variable.

### UI Tweaks

- Fixed issue where "Jump to Top" button was spread out too far.
- Fixed alignment of "Refresh" button.

---

## [0.9.92] - 2026-03-15

### Added

- [#133](https://github.com/mediux-team/aura/issues/133) Added option to remove "Overlay" label from Plex media items only when a poster image is downloaded. This allows Kometa to reprocess the image and apply the overlays. This is a Plex exclusive feature and can only be used if you have "Overlay" in your "Remove" list for the Plex application under "LabelsAndTags".

### Fixed

- Fixed issue where Plex labels were not being applied for each selected image type during downloads.

---

## [0.9.91] - 2026-03-14

### Added

- Added option to test notification templates in the Settings/Notifications section. This will send a test notification with the current template to the configured notification providers to allow you to see how the notification will look.
- Added option to customize the "Auto-Download" Notification title and message.
- Added option to customize the "Download Queue" Notification title and message.
- Added option to customize the "New Sets Available for Ignored Items" Notification title and message.
- Added option to customize the "Check For Media Item Changes Job" Notification title and message.
- Added option to customize the "Sonarr" Notification title and message.

### Fixed

- Fixed issue where Clear Temp Images button was pointing to an old route that was removed in the backend rewrite, now it points to the correct route for clearing temp images.

---

## [0.9.90] - 2026-03-13

### Added

- Added support for Mixed library type for Jellyfin/Emby media servers.

### Fixed

- Fixed issue where Library Titles with leading/trailing whitespace would not be filtered correctly on the Saved Sets page.

---

## [0.9.89] - 2026-03-12

### Added

- Added option to reapply images to Plex Items when they are refreshed in Plex. Plex exclusive feature. Shoutout to Geralt for the suggestion and most of the implementation!
- Added option to change "Items Per Page" on all pages. Shoutout to Geralt for the implementation!

### Fixed

- Reduced database file size by improving automatic SQLite vacuuming.
- Fixed issue where Media Items that no longer exist on the Media Server and had no sets available for them would still show up in Rating Key Change Job (now named: Media Item Change Job).
- Fixed issue where Duration/Size changes were not being detected properly for Autodownload checks. This causes images to be redownloaded when there are minor system-level changes that occur to the media files (e.g. metadata changes, container changes, etc.) that do not actually indicate a real change to the media item that would require new images. This is fixed by adding a threshold for size and duration changes to be considered a real change that requires new images.

---

## [0.9.88] - 2026-03-11

### Fixed

- Fixed issue where episode size changes were not being detected properly for Plex media servers.
- Fixed issue where titlecards for Special Seasons had blank season numbers, causing issues with autodownload and viewing titlecards on the media item page.

---

## [0.9.87] - 2026-03-10

### Fixed

- Fixed issue where backdrop and poster images were not being downloaded because of the batch processing changes. This was due to the download happening too quickly and the media server not having enough time to update the images before the next download was attempted. This has been fixed by splitting the batch processing into 3 steps: first it will download the posters, then the backdrops, and finally the season posters and titlecards. This allows the media server to update the images properly before the next download is attempted.
- Fixed issue where Jellyfin/Emby Boxsets/Collections that contained shows were being duplicated on the Home Page. This was due to the way the media server was returning the items in the set. This has been fixed by removing any shows/seasons/episodes from the Boxset/Collection item.

---

## [0.9.86] - 2026-03-09

### Added

- New batch processing for downloads to improve performance when downloading large sets of images.
- Added new Filter option for Home page that allows you to filter out Media Items that have no sets available for them. This is to help users who have large libraries and want to focus on items that have sets available.

---

## [0.9.85] - 2026-03-09

### Added

- Added auto-refresh to the App Loading page every 3 seconds to check if the backend API is ready, improving user experience during startup.

### Fixed

- Fixed issue where App Loading page was not working properly when the backend was still booting up.

---

## [0.9.84] - 2026-03-09

### Added

- Added new optional limit parameter to the API route for fetching media server items to allow limiting the number of items returned for better performance on large libraries.
- New shared http client for faster requests to external services.

### Fixed

- Fixed issue where Autodownload was not respecting the "Autodownload Off" for Saved Sets.
- Fixed issue where Autodownload would not properly display reason for redownload for episode changes.
- Readded Fetch Episode Last Updated Date logic as an optional part of the startup and home page fetching. This was because it slows down significantly when fetching large libraries, but it is needed for the recently added sorting by recently added episodes on the Home Page. This is now an optional part of the startup and home page fetching that can be enabled with the `EnableSortByEpisodeAddedDate` config option under the MediaServer section.
- Fixed Panic error for Jellyfin/Emby users when Media Item is not found.
- Fixed issue where size of episode for Jellyfin/Emby media servers was not being set. Since this is now fixed, it may cause autodownload to redownload episodes for these media servers since the size will now be different than what is currently in the database.
- Removed redundant code for refreshing metadata for Plex, increasing performance when applying images to Plex media items.

---

## [0.9.83] - 2026-03-07

### Added

- Added number of images in each download type to the download modal for better context when downloading images.

### Fixed

- Standardized the way filters use types for safety.

---

## [0.9.82] - 2026-03-07

### Fixed

- Fixed issue where logging was not occurring for scheduled jobs. This was due to a missing call to log the logger after the job function was executed. This has been fixed by adding a call to `ld.Log()` at the end of each job function.
- Fixed issue where User Page "In DB" filter would not work correctly.
- Fixed issue where some downloads were not reaching 100% in the Download Modal due to a mismatch in the way progress was being calculated.

---

## [0.9.81] - 2026-03-06

### Added

- Added sorting and tracking of episode last added date for better user experience when sorting by recently added episodes on the Home Page.

### Fixed

- Fixed issue where sorting was not working on the User Page.
- Fixed issue where Sonarr webhook would not find Media Item in Media Server after 10 second wait, increased retries and added more logging for better debugging of this process.
- Fixed issue where Boxsets would query Media Server for each item in the set, causing performance issues for large sets. Now it will query for the by set when accordion is opened and cache the results for future use.
- Fixed issue where Showsets would query Media Server for each item in the sets, causing performance issues for large sets. Now it will query for the by set when scrolled into view and cache the results for future use.

---

## [0.9.80] - 2026-02-16

### Breaking

- This is a massive rewrite of the backend to organize the codebase better and prepare for future features. Because of this, there are likely to be some bugs that slipped through testing. Please report any issues that you find to the Github issue page.
- There is a new config structure that is used internally. Please make a backup of your DB file and your config.yaml file just in case.

### Added

- New database schema. This is a breaking change, but all existing data should be migrated automatically. The new schema is more organized and will allow for better performance and future features.
- New App Loading page so that you can see the current status of the backend API.
- New ignore feature will allow you to mark an item as ignored until a set is available for it. This option is only available for items with no sets.
- New User Preference option to allow viewing of the MediUX image date last modified.
- New Custom Notifications feature to allow users to create their own custom notifications for different events in the app.

---

## [0.9.77] - 2026-01-15

### Fixed

- Fixed issue where Series didn't have any Seasons/Episodes, causing panic error during AutoDownload.
- Fixed issue where Manual Import from MediUX would not properly handle missing information.
- Reordered startup process to ensure database is initialized before attempting to connect to external services.
- Fixed issue where database had inflated size due to migration. Added automatic vacuuming after migration to reduce database size.

---

## [0.9.76] - 2026-01-09

### Added

- Added new Login With Plex button for easier authentication with Plex Media Servers.
- Added multiple retry logic for connecting with Sonarr/Radarr during startup for better reliability.

### Fixed

- Fixed default logging level to INFO when onboarding.
- Fixed issue where if no Season Posters are found during AutoDownload, it would cause panic error.
- Fixed issue where Sonarr Webhook integration would update database even if no images were downloaded.

---

## [0.9.75] - 2026-01-05

### Added

- Added new clear search button to Search Bar in Navbar for better user experience.

---

## [0.9.74] - 2025-12-31

### Added

- Added new "Manual YAML Import" action. This will allow you to use the YAML from MediUX to manually import poster sets to your media server. Keep in mind that downloads through this method will not be tracked in the aura database, so auto-downloads and rechecks will not apply to these sets.

### Fixed

- Fixed issue where rating modal was being cut off on smaller screens.

---

## [0.9.73] - 2025-12-30

### Added

- Revamp Sonarr Webhook integration so that it is more robust and better at handling errors. Will now handle Season Poster downloads too.

---

## [0.9.72] - 2025-12-30

### Added

- Added better colors to "New Version Available" footer for better visibility.
- Added "New Version Available" to Settings Icon for better visibility.
- Added option to add labels/tags for each selected type in the Settings/Onboarding UI.
- Moved "Refresh Metadata", "Rate", "Ignore Set" and "View Saved Sets" option to new dropdown menu on Media Item page.

---

## [0.9.71] - 2025-12-29

### Added

- Added new option to refresh metadata for Media Items from Media Item Page. For Shows, this will allow you to refresh metadata for specific seasons as well.
- Added option to rate items in your Plex library from the Media Item Page.

---

## [0.9.70] - 2025-12-27

### Added

- Added better logic for checking Plex images when saving locally.

---

## [0.9.69] - 2025-12-26

### Added

- Added better UI for Recheck Status output on the Saved Sets Page.
- Added 'Clear All' button to the Recheck Status output on the Saved Sets Page for better user experience.

### Fixed

- Fixed issue where aura would select already selected image when downloading new images.
- Fixed issue where "-thumb" suffix was not being added to titlecard images. This is to standardize naming conventions between Plex/Emby/Jellyfin.
- Fixed issue where notifications would be sent even when the Notifications section was disabled in the config.

---

## [0.9.68] - 2025-12-19

### Added

- Added list of image types present in the database to the Database icon popover in the MediUX Carousel for better context.

### Fixed

- Fixed issue where using "static" episode naming convention would cause errors when downloading Titlecards with non-standard episode numbers (e.g. 1x03).
- Fixed typo in Download Modal error message for Titlecards and Special Season Posters.
- Fixed issue where Download Modal popover for existing database items would be cut off on smaller screens.
- Fixed issue where Download Modal item would not show green border when all tasks were successful.
- Fixed issue where Gotify token would be masked after changing it in the Settings Page.

---

## [0.9.67] - 2025-12-17

### Added

- Revamped Download Modal logic to allow for better handling for failed downloads.
- Added more icons to Download Modal buttons for better visual context.

### Fixed

- Fixed issue where Download Modal would not properly update button text when toggling between "Add to Database Only" and normal download options.
- Fixed hydration issue in Download Modal and Saved Sets Page.
- Fixed issue where Download Modal would not show cursor pointer on Database icon hover.
- Fixed issue where Download Modal button icon would not update properly when toggling between options.

---

## [0.9.66] - 2025-12-16

### Added

- Changed Download Modal to show progress inline with image type for each item.
- Changed Download Modal progress bar to show current step in download process.
- Changed Download Modal to show currently applied sets for better context when downloading images.

### Fixed

- Fixed issue where Download Modal would not show proper error message when download failed.

---

## [0.9.65] - 2025-12-12

### Fixed

- Fixed issue where refreshing on the User Page would cause library section options to not load correctly.

---

## [0.9.64] - 2025-12-11

### Breaking

- SeasonNamingConvention config option has been removed. Please update your configuration accordingly. Read below for more information.

### Added

- Standardized naming convention for image files. This is to help future proof users who want to migrate from Plex to Emby/Jellyfin. The new naming conventions are as follows:
  - Posters: Movie/poster.jpg or Show/poster.jpg
  - Backdrops: Movie/backdrop.jpg or Show/backdrop.jpg
  - Season Posters: Show/seasonXX-poster.jpg
  - Special Season Posters: Show/season-specials-poster.jpg
  - Titlecards: Show/Season #/episode.jpg

  Please note that if you were using SeasonNamingConvention before, this is no longer supported. SeasonNamingConvention was using to determine the Season number but is no longer needed for the new format since all images are saved in root folder. Episode naming conventions remain unchanged. Episode naming for those using "static" will now use the currrent episode numbering format (e.g. S01E01.jpg or S1E1.jpg).

### Fixed

- Fixed issue where running aura in Docker for Windows would cause errors with path names not matching.

---

## [0.9.63] - 2025-12-09

### Fixed

- Fixed issue where response is nil when MediUX returns an error, causing a panic.

---

## [0.9.62] - 2025-12-09

### Fixed

- Fixed issue where Special Season Posters were not being properly named.
- [#120](https://github.com/mediux-team/aura/issues/120) - Fixed issue where aura would fail to start when external applications were unreachable during startup (e.g. MediUX, Media Server, Sonarr, Radarr).
- Clarify port number for Sonarr in Webhook documentation.

---

## [0.9.61] - 2025-11-18

### Added

- Added Saved Sets to search functionality.
- Added image to Saved Sets table for better visual identification of sets.

### Fixed

- Fixed the layout of the cards so that the badges are aligned properly in cards.
- [#116](https://github.com/mediux-team/aura/issues/116) - Fixed issue where MediUX token validation would fail if the MediUX service was unreachable, now it properly handles connection errors.
- Improved date formatting to show hours and minutes for recent updates
- Fixed issue where search queries with multiple words would not return expected results.
- Fixed issue where search bar was not being updated when clicking on Database icon in Media Item Page.
- Fixed alignment of Uploader name and avatar in Download Modal for better visual consistency.

---

## [0.9.60] - 2025-11-17

### Added

- Added more breakpoints for larger screens (3xl, 4xl, 5xl, 6xl) to support ultra-wide and 4K/5K/8K monitors.

### Fixed

- Fixed issue with backdrops not working in Emby.
- Fixed issue where multi-set Saved Sets would not save correctly when one was marked for deletion.
- Fixed issue where Selected Types would throw error when undefined in Saved Sets Page.

---

## [0.9.59] - 2025-11-16

### Added

- Added ability to Redownload titlecards when Sonarr episode file is upgrade. This requires you to set up a custom webhook connection from Sonarr to aura. View the [documentation](https://mediux-team.github.io/aura/sonarr-webhook-integration) for more details.

### Fixed

- Fixed issue where undefined possible action paths would cause error when determining main label for log entries.

---

## [0.9.58] - 2025-11-15

### Added

- Added Bulk Actions to the Saved Sets Page. You can now, force recheck of autodownload, apply tags/labels and delete sets.
- Added total number of sets for each MediUX User in the search results for better context.
- Changed default tab on User Page to "Show Sets" and "Movie Sets" when no Box Sets are available.
- Changed library filter option on User Page to not require unselecting of previous library selection.

### Fixed

- Fixed issue where using the back button would revert page number to 1 instead of the last visited page.

---

## [0.9.57] - 2025-11-14

### Breaking

- The LabelsAndTagsProvider config section has been updated. The field `AddLabelsForSelectedTypes` has been renamed to `AddLabelTagForSelectedTypes` to better reflect its purpose of adding labels in Plex and tags in Sonarr/Radarr. Please update your configuration accordingly. This is a hidden setting (not available in the UI) to add labels/tags for each selected image type during downloads to Plex/Sonarr/Radarr.

### Added

- Added new search bar component to allow searching for Media Items and MediUX Users from anywhere in the app.
- Added Avatar images to the MediUX Users for better visual identification.
- Added some color to the Edit button on the Settings Page for better visibility.
- Added option to add tags in Sonarr/Radarr for each selected image type during downloads. This is a hidden setting (not available in the UI) called `AddLabelTagForSelectedTypes` under the LabelsAndTagsProvider config section.
- Updated changelog format to show which version you are currently on and the changes since your last update.
- Updated Movie Boxsets to use the new Responsive Grid layout for better visibility of items.

### Fixed

- Fixed issue where saving the new config would create a new config.yaml file instead of overwriting existing config.yml.
- Fixed issue where clicking on a Media Item from the Collection Items Page would throw an error for Emby/Jellyfin media servers.
- Fixed issue where images were not being applied correctly for Emby/Jellyfin.
- Fixed issue where Media Item Title on Collection Items Page was causing misalignment in the Carousel.
- Fixed issue where Force Recheck for Auto-Download was not working correctly for large sets.
- Fixed Collections Download modal "Cancel" button to match Main Download modal.
- Cleaned up some inconsistent naming for MediUX in various places.

---

## [0.9.56] - 2025-11-11

### Added

- Added support for Collections in Emby and Jellyfin media servers.
- Changed the Carousel within Collections to be a Responsive Grid for viewing more items at once.

### Fixed

- Fixed issue with Emby/Jellyfin where downloading a Backdrop image would cause it to be uploaded but not selected.

---

## [0.9.55] - 2025-11-11

### Fixed

- Fixed issue where backend didn't pass back info about whether media item exists in database to frontend for download modal.
- Fixed panic error where Sonarr/Radarr didn't find the TMDB ID in the response.
- Fixed issue where login page would not redirect after successful login if user was already authenticated.

---

## [0.9.54] - 2025-11-10

### Added

- Added responsive grid for all pages to improve layout on different screen sizes.
- Added hidden option to add labels to Plex for each selected image type.
- Added support for TMDB Poster and Backdrop URLs in the download queue image selection logic.

### Fixed

- Fixed missing User-Agent header in requests to MediUX GraphQL API.
- Fixed issue where download queue was having panics when Poster for set was empty.
- Fixed issue where pagination was not being reset when number of items per page was changed on another page.

---

## [0.9.53] - 2025-11-09

### Added

- Added a view density slider to allow users to customize the size of Images in the carousel views. This setting is saved in User Preferences.

---

## [0.9.52] - 2025-11-09

### Added

- [#112](https://github.com/mediux-team/aura/issues/112) - Collections Page will now respect User Preferences for Download Defaults when opening the Collections Download Modal.

### Fixed

- [#113](https://github.com/mediux-team/aura/issues/113) - Fixed issue where Collections with no media items were being shown on the Collections Page.

---

## [0.9.51] - 2025-11-07

### Added

- Added new route and function to get status of last download in the download queue.

### Fixed

- Fixed issue where download modal was not selecting correct default image type based on user preferences.

---

## [0.9.50] - 2025-11-06

### Added

- Added Collections Page to handle applying Posters and Backdrops to a Collection within Plex. This is a Plex exclusive feature (for now).
- Added aura logo to blank images for better user experience when images are missing.

### Fixed

- Fixed issue with Autodownload not filtering out Seasons/Titlecards that are not present on Media Server.
- Fixed issue where trying to enable "Save Images Locally" during initial onboarding would cause error.
- Fixed issue where Media Server images were no longer being downscaled correctly.
- Fixed issue where Cache Images would cause smaller images to be used even when Mediux.DownloadQuality was set to "original".
- Fixed issue where fetching image from Media Server would not throw an error if the media item did not exist.
- Fixed Documentation to show how to manually edit Config file for MediaServer.Libraries Section.
- Fixed issue where Log Filter actions were not sorted within the Group.

---

## [0.9.49] - 2025-11-02

### Breaking

- If you use Plex as your Media Server, the config option for Season Naming Convention has been moved under the Images -> SaveImagesLocally section. Please update your configuration accordingly. View the [documentation](https://mediux-team.github.io/aura/config#saveimageslocallyseasonnamingconvention) for more details.

### Added

- Added support for Episode Naming Convention under the Images -> SaveImagesLocally section for Plex Media Servers. This allows you to customize how episode files are named when saving images locally. View the [documentation](https://mediux-team.github.io/aura/config#saveimageslocallyepisodenamingconvention) for more details.
- Added new Not Found (404) page for better user experience when navigating to invalid routes.
- Added new Error (500) page for better user experience when the application encounters server errors.
- Added Browser Source Mapping for easier debugging of frontend issues.

### Fixed

- Fixed issue where adding first Notification provider would throw an error due to undefined config state

---

## [0.9.48] - 2025-11-02

### Added

- [#108](https://github.com/mediux-team/aura/issues/108) MediUX images that have a Blurhash will now show a Blurhash placeholder while loading for a better user experience.
- [#110](https://github.com/mediux-team/aura/issues/110) Added support for custom Webhook notification provider

### Fixed

- [#106](https://github.com/mediux-team/aura/issues/106) Fixed issue where images for Download Queue were not showing centered correctly on larger screens
- [#107](https://github.com/mediux-team/aura/issues/107) Fixed issue where season posters were not being downloaded when in Download Queue
- [#109](https://github.com/mediux-team/aura/issues/109) Fixed issue where large poster sets were not being added to the database.

---

## [0.9.47] - 2025-11-02

### Added

- Added a new Download Queue Page to help manage failed and in-progress downloads. You can redownload items with warnings or errors, and remove files from the queue.
- Added notifications for Download Queue events so you are informed of progress and issues as they happen.
- Added logging details to App Startup to help diagnose issues during initialization.

### Fixed

- Fixed issue with download queue not processing multiple downloads correctly when queued in quick succession.
- Fixed issue with Logs Page not showing up correctly on mobile devices.
- Fixed error handling when Plex doesn't return posters the first time.
- Changed Plex/Sonarr/Radarr label and tag handling to only occur when items are added to the database, instead of during every file download.
- Moved database queue route logic to a separate function for better organization.

---

## [0.9.46] - 2025-11-01

### Added

- Plex Only: Try to dynamically get the season path from episodes on file (falls back to Season 1 or Season 01 - based on Season Naming Conventions)

### Fixed

- Changed exported log file name for clarity

---

## [0.9.45] - 2025-11-01

### Added

- Added 🎉 emojis to changelog headings for better visibility
- Added border to dialog content for better visual distinction
- Updated all filters to use dialog for better visual consistency

---

## [0.9.44] - 2025-11-01

### Added

- Logs Page will now remember filter settings between visits using local storage
- Added backend pagination support for log entries to improve performance on large log files
- Added backend filtering support for log levels, statuses, and actions to enhance log retrieval

### Fixed

- Add image validation and loading state to DimmedBackground component
- Include timestamp in download queue JSON file names to handle multiple sets
- Removed frontend log filtering logic to rely solely on backend filtering for consistency and performance

---

## [0.9.43] - 2025-10-31

### Fixed

- Fixed issue with Plex token not being sent in headers for FetchLibrarySectionOptions and GetMediaServerStatus requests

---

## [0.9.42b] - 2025-10-31

### Added

- Standardized Filters on Home Screen to match Saved Sets and Logs page filters
- Combined Sort and Filter into one section for better UX

### Fixed

- Fixed Docker Pulls badge link in README
- Fixed issue on Saved Sets page DB Query where pagination was not working correctly when multiple poster sets exist for a media item
- Fixed issue on Saved Sets page where sort order was not being reset when changed
- Fixed text on Logs Filter drawer description

---

## [0.9.42] - 2025-10-30

### Fixed

- [#104](https://github.com/mediux-team/aura/issues/104) - Fixed issue with padding on download modal causing misalignment

---

## [0.9.41] - 2025-10-29

### Added

- Added support for adding items to a download queue for better management of multiple downloads

---

## [0.9.40] - 2025-10-27

### Breaking

- Updated log storage format to JSONL, previous log files will not be compatible

### Added

- Revamped the logging system to use JSONL format for better structure and parsing
- Revamped the Logs page to display structured log entries with expandable details
- Added ability to export individual log entries as JSON files
- Logs will also now auto-rotate based on size and age to manage disk space better

---

## [0.9.30] - 2025-10-03

### Added

- Enhance Download Modal to include previous download history for better user tracking
- Can now cycle through poster and season posters on the media item page for series (using touch or mouse drag)
- Added --user support for docker images to run as non-root user
- Added UMASK environment variable support for setting file permissions on downloaded images
- Support for configuring Sonarr/Radarr instances
- Support for setting tags in Sonarr
- Support for setting tags in Radarr
- Added support for testing Sonarr and Radarr connections individually
- Added status indicators for Sonarr and Radarr in settings
- Added support for testing Notification providers individually
- Added status indicators for Notification providers in settings
- Added support for force checking Movies for Rating Key and Path changes on Saved Sets page
- Show already downloaded poster sets at the top of the poster selection carousels

### Fixed

- Updated error details to use structured maps instead of formatted strings for better clarity and consistency
- Reduce size of docker image by switching to a smaller base image and multi-stage builds
- Migrated Database to new structure. TMDB is the main key for Media Items. See breaking changes below.
- Plex labels are now added asynchronously to improve performance when downloading images
- Autodownload will now check for changes to Rating Key (which can change when Media Items are deleted/re-added). This uses TMDB ID as the unique identifier.
- Autodownload will now check for changes to Media Item path (which can change on upgrade or if the file is moved). This is for movies and episodes.
- Fixed issue with clutter on Settings/Onboarding page when item is changed or error on field validation.
- Return Media Item details, Posters and User/Follow Hides in one response to reduce number of API calls

### Breaking

- Database schema has changed. Previous database file should be backed up automatically. All previous entries should be migrated automatically. Any issues should be available in a file called
  `migration_warning_v1.txt` in the same directory as your database.

---

## [0.9.29] - 2025-10-02

### Added

- Change button variant to ghost and update styles for consistency in JumpToTop and RefreshButton components
- [#98](https://github.com/mediux-team/aura/issues/98) Mask sensitive information in logging for Pushover notifications and media server configuration
- Change home page loading progress bar to be front and center for better visibility on larger libraries
- Changed home page loading sections to use a skeleton loader for better user experience

### Fixed

- [#87](https://github.com/mediux-team/aura/issues/87) Fixed issue with poster update failing after Plex movie file is replaced
- Adjust footer padding and link text size for improved layout consistency

---

## [0.9.28] - 2025-10-01

### Added

- Added ability to save images locally with configurable path
- Added icons to changelog headings for better visibility
- Added breaking section to changelog for important changes

### Fixed

- Remove cache images from Media Server logic so that images are always fresh
- [#99](https://github.com/mediux-team/aura/issues/99) - Fixed issue with aura logo in Home Screen icon not having enough padding
- Remove option for Tags from non-Plex media servers
- Remove option for SaveImagesLocally from non-Plex media servers

### Breaking

- If you use SaveImagesNextToContent, please change over to the new SaveImagesLocally option in your config file. The old option has been removed. View the [documentation](https://mediux-team.github.io/aura/config#saveimageslocallyenabled) for more details.

---

## [0.9.27] - 2025-10-01

### Added

- Added tab navigation for settings and user preferences, enhancing UI organization
- Added release notes dialog to display changelog updates upon new version detection
- Enhance Media Server and MediUX connection with status indicators

### Fixed

- Update search bar to remove on-click animation for improved user experience
- Fixed issue with plex not returning posters
- Update tab triggers in UserSetPage for improved styling and user interaction
- Changed settings cog color to grey for better visual integration
- Update layout and metadata for improved web app manifest and icons
- Add 'select-none' class to SelectTrigger components for improved styling
- Fixed Media Item Page background so that it doesn't move when scrollbar is hidden/shown
- Stop flickering on test connection button by adding an artificial delay

---

## [0.9.26] - 2025-09-25

### Added

- Added GitHub icon next to issue links in changelog for better visibility

### Fixed

- Improve button active state on click for enhanced user experience
- Prevent text selection in badge component for improved usability
- Standardize Destructive button styles across the application
- Rename "Default Image Types" to "Download Defaults" in User Preferences for clarity

---

## [0.9.25] - 2025-09-25

### Added

- [#96](https://github.com/mediux-team/aura/issues/96) - Added new popup confirmation for destructive actions

### Fixed

- Fixed issue with clearing app cache not working properly on User Preferences Store

---

## [0.9.24] - 2025-09-25

### Added

- Added new changelog page

### Fixed

- Fixed issue with auth token handling

---
