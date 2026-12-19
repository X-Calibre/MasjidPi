# MasjidFrame Appliance User Guide

MasjidFrame brings live masjid audio, Islamic radio and a rotating MasjidBoard display into one home appliance. This guide describes v1.7.0-rc.5 and starts with the portrait touchscreen appliance. Your appliance may have **Board**, **Listen**, or both enabled; controls for an unavailable component will not appear.

All screenshots in this guide are from **v1.6.7** and are retained as earlier-version examples. The screenshots predate the System tab, audio setup and touchscreen output selector.

## Get started on the appliance

1. Connect the appliance to power and wait for the welcome screen. On a new portrait appliance, setup opens automatically.
2. Choose a **2.4 GHz Wi-Fi** network. For a network that is not listed, choose **Add hidden network**, enter its exact name and select its security type. Enter the password with the on-screen keyboard, then select **Connect**. The appliance checks the date and time before opening location setup. If the clock has not synchronised after 30 seconds, tap **Retry** or **Continue Anyway**. MasjidBoard may need the correct time before it can connect.
3. Choose your country, province or region, town or city, and time zone. Select **Find masjids**, then choose a MasjidBoard. If the masjid catalogue is temporarily unavailable, use the on-screen retry or **Set up Board later** option.
4. If Listen is installed and no masjid audio is selected, **Choose masjid audio** offers LiveMasjid streams. Check the town of any suggested match or search for a different masjid with the on-screen keyboard. You can choose an offline stream. **Save and listen** adds the selected audio stream to Favourites and enables listening, including after a restart. **Set up later** leaves audio settings unchanged. This choice is available even if you defer Board setup.
5. Review the selections and tap **Start MasjidFrame**. The appliance opens the Board. Subsequent boots go straight to the configured display. If you chose **Set up Board later**, it shows **MasjidBoard is not configured**, including after a reboot. Select **Set up MasjidBoard** to return directly to Step 2; you do not need to repeat Wi-Fi setup.

![MasjidFrame Wi-Fi setup with available networks and Add hidden network](images/user-guide/setup-wifi-v1.6.7.png)

*Wi-Fi setup — 720 × 1280 appliance browser preview. Network names are blurred for privacy. Screenshot from v1.6.7.*

![MasjidFrame location setup with South Africa, Gauteng, Laudium and Africa/Johannesburg selected](images/user-guide/setup-location-v1.6.7.png)

*Location setup — 720 × 1280 appliance browser preview, before selecting Find masjids. Screenshot from v1.6.7.*

![MasjidBoard is not configured message with Set up MasjidBoard action](images/user-guide/board-deferred-v1.6.7.png)

*Deferred Board setup — staged 720 × 1280 browser preview of the application's existing message. The message was temporarily shown in the browser; saved masjid selections were unchanged. Screenshot from v1.6.7.*

After connecting, the screen gives an IP address and, where your network supplies one, a network address. Keep either address for opening the full controls from your phone or computer. You can find them again under **Network** in the touchscreen controls. The appliance and your phone or computer must be able to reach each other on the local network.

## Read the Board

The Board rotates through prayer times, a countdown to the next event and available notices for your selected masjids. The first selected masjid supplies shared Daily Times. On the portrait display, each selected masjid gets its own Salaah Times slide, followed by its notices. Shared Ayah, Hadith, Sunnah and Economic Indicator pages appear after the masjid-specific content, when enabled.

In landscape, enabled Ayah, Hadith and Sunnah cards appear together in that order, with more height given to longer content and text sized to fit. If the cards cannot fit at the minimum readable size, they appear on separate daily slides. Portrait keeps separate daily-content slides.

Funeral and Nikaah cards show **Funeral Notice** and **Nikaah Notice** above the names. Detailed landscape funeral, Nikaah, Eid and contribution cards use the full notice column; shorter notices may share a two-card slide and separate if their text cannot fit. Portrait notices use full-height cards with grouped details and larger fitted text. Contributions stack labels above values in both layouts. The landscape Economic Indicators table follows the portrait style, and Dua after Adhan sizes its Arabic and English sections independently.

Some items appear only when the source masjid publishes them, including Jumu’ah details, programmes, funerals and Salaah changes. A notice shows its source masjid. The optional **Dua after Adhan** appears for five minutes after a listed Adhan for the first selected masjid; it is off by default. The Board can keep showing the last good timetable if a source is temporarily unavailable. Use **Board → Status** in the Web UI to check whether data is current or cached.

![Portrait MasjidBoard showing a representative Salaah Times slide](images/user-guide/board-portrait-v1.6.7.png)

*Salaah Times — 720 × 1280 appliance browser preview. Screenshot from v1.6.7.*

## Control the appliance by touch

On the 720 × 1280 portrait display, swiping down from the **top** opens **Quick Settings**. Adjust display brightness and volume, select the audio output, or choose Scheduled Play, Play Now or Stop Radio. Swipe up from the **bottom** to open the main control sheet. The Board pauses its slide rotation while a sheet is open and resumes when you close it; idle sheets close after one minute. Close a sheet with its × button, its handle or a tap outside it.

![Quick Settings sheet with brightness, volume and Radio actions](images/user-guide/quick-settings-v1.6.7.png)

*Quick Settings — 720 × 1280 appliance browser preview. Screenshot from v1.6.7.*

![Touchscreen main controls with Masjid, Radio, Theme, Network and Updates tabs](images/user-guide/touch-controls-v1.6.7.png)

*Main control sheet, Masjid tab — 720 × 1280 appliance browser preview. Screenshot from v1.6.7.*

| Main control tab | What you can do |
|---|---|
| **Masjid** | Choose a favourite masjid, play it, or stop Listen. Add favourites in the Web UI first. |
| **Radio** | Choose a station, return to scheduled playback, play it temporarily, or stop Radio. |
| **Theme** | Choose and save a Board colour theme. |
| **Network** | View the appliance's access address or change Wi-Fi. |
| **System** | Check for releases, approve or postpone an offered release, and install a verified update now. Reset the appliance to start setup again. |

To change Wi-Fi later, open **Network → Change Wi-Fi network**. Opening or leaving the setup screen does not disconnect the existing network; a new connection takes effect after it succeeds. Use **Back to board** if you decide to keep the current connection.

## Open the full controls on another device

On a phone, tablet or computer on the same reachable network, enter the address shown on the appliance, for example:

```text
http://192.168.1.25:8080
```

The number above is an example; use **your appliance's address**. This is the MasjidFrame Web UI. Its **Listen**, **Board** and **System** pages offer more settings than the touch controls. You may close the browser afterward; the appliance keeps working. The Web UI's System, Light or Dark appearance is separate from the Board colour theme.

### Choose which masjids appear on the Board

Open **Board → Masjids**. Choose the location scope and select **Save Locations**. Search the resulting list, choose one to three masjids, and place them in the desired order. Adding, removing and reordering selected masjids saves automatically. A selected masjid can have its detailed Friday Jumu’ah schedule enabled or disabled independently when source data is available.

![Web UI Board configuration showing selected masjids and ordering controls](images/user-guide/board-config-v1.6.7.png)

*Board → Masjids in the Web UI. Screenshot from v1.6.7.*

### Choose the display content

Open **Board → Display**. Select a theme, a slide duration from 5 to 60 seconds, and which shared content to show: Daily Ayah, Daily Hadith, Daily Sunnah, Islamic Economic Indicators and Dua after Adhan. Changes are saved automatically. The physical display profile is selected from the attached hardware; the browser preview does not change the attached screen. With Raspberry Pi Touch Display 2 detected, use **Preview MasjidFrame Display**; the generic **Open Display Preview** button is hidden.

MasjidFrame checks enabled shared Ayah, Hadith and Sunnah content with its normal notice refresh, usually every **30 minutes**, and continues showing the last good content during a source outage. A source may leave an item unchanged across multiple checks.

![Web UI Display settings with themes, daily content controls and Preview MasjidFrame Display](images/user-guide/board-display-v1.6.7.png)

*Board → Display in the Web UI. Screenshot from v1.6.7.*

### Check the Board's data

Open **Board → Status** to see whether each selected timetable is **Current**, **Stale** or **Unavailable**. Select **Refresh Timetables** to request a new check. An upstream failure may prevent a refresh even when the cached Board remains visible.

## Listen to a masjid and Radio

The selected masjid always takes priority. If it begins broadcasting while Radio is playing, MasjidFrame switches to the masjid. When the masjid goes offline, Radio can return according to its schedule and resume delay. **Now Playing** tells you whether the appliance is playing a masjid, playing Radio, waiting or stopped.

In **Listen → Masjid**, choose your primary masjid, add frequently used masjids to **Favourites** and arrange them for the touchscreen. Selecting a masjid saves the selection. Use **Start Listening** in the Web UI or **Play Masjid** on the touchscreen to start Listen. Use **Stop** in the Web UI or **Stop Listening** on the touchscreen to stop all Listen audio. The Board continues displaying content.

![Web UI Listen page showing Now Playing, Start Listening, Stop and masjid favourites](images/user-guide/listen-controls-v1.6.7.png)

*Listen → Masjid in the Web UI. Screenshot from v1.6.7.*

In **Listen → Radio**, choose a station and select one of these modes. **Play on Schedule** and **Play Now** enable Radio. If Listen is stopped, also select **Start Listening** in the Web UI; touchscreen Radio actions start Listen automatically. The touchscreen calls **Play on Schedule** **Scheduled Play**.

| Mode | Effect |
|---|---|
| **Play on Schedule** | Radio plays when permitted by its daily times, the masjid's offline state and the resume delay. Disable the daily time limit to allow Radio all day. |
| **Play Now** | Temporarily plays Radio while the masjid is offline, even during quiet time or a pending resume delay. The next relevant event returns to scheduled behaviour. |
| **Stop Radio** | Keeps Radio off until you select another mode. The masjid can still play. |

The Radio resume delay is adjustable from 1 to 30 minutes. Under **Daily Radio hours**, enable **Limit Radio to these hours**, set **Radio starts at** and **Radio stops at**, then select **Save schedule**. Times use the appliance's configured time zone. A daily Radio window can cross midnight. These settings affect Radio only; a live masjid remains available at any time. The separate Masjid and Radio volume controls range from 0% to 150%; values above 100% amplify software audio and can distort loud sources.

![Web UI Radio controls with daily hours, time fields and Save schedule](images/user-guide/radio-schedule-v1.6.7.png)

*Listen → Radio in the Web UI. Screenshot from v1.6.7.*

Swipe down from the top of the touchscreen and tap an output under **Quick Settings → Audio Output**. A tick marks the current output. Tap **Refresh** after connecting an adapter. You can also switch outputs from **Listen → Audio** in the Web UI. Both interfaces share one saved selection. In appliance mode, only these detected outputs are offered:

| Output | Connection |
|---|---|
| **MasjidFrame Built-In Audio** | The supported Waveshare USB audio adapter. |
| **External Stereo Output** | The Raspberry Pi 3.5 mm stereo jack, for external speakers or an amplifier. |

HDMI, the default output and unrelated USB devices are hidden in appliance mode. A missing output is not offered; **Refresh Devices** checks the available devices again. Other Linux installations retain their usual output list. A portrait browser preview alone does not change the device list.

On first run, MasjidFrame automatically selects **MasjidFrame Built-In Audio** when the supported built-in USB audio device is detected. An existing saved output selection is preserved. **Master Volume** is available only when the output exposes a controllable hardware mixer; the Masjid and Radio volume controls still work without one. Saved output and normal Listen settings survive a restart or update. **Play Now** is temporary and should not be relied on after a reboot.

![Web UI Audio output with MasjidFrame Built-In Audio selected and Master Volume](images/user-guide/audio-output-v1.6.7.png)

*Listen → Audio in the Web UI. Screenshot from v1.6.7.*

### Common setups

- **Radio during the day:** Select **Play on Schedule**, enable **Limit Radio to these hours**, set the start and stop times, and select **Save schedule**. Select **Start Listening** if Listen is stopped.
- **Masjid only:** Select **Stop Radio**, then **Start Listening** or **Play Masjid**.
- **Silence the appliance:** Select **Stop** in the Web UI or **Stop Listening** on the touchscreen. The Board continues displaying content if enabled.

## Reset Settings

On a Raspberry Pi appliance with Board installed, open **System → Reset Settings** on the touchscreen or in the Web UI. Hold the red button for five seconds until the progress bar fills. To cancel, release before five seconds. Sliding off the button may leave the countdown running. Either screen can complete the reset independently.

**This permanently removes all saved Wi-Fi profiles**, including those added outside MasjidFrame. It also clears selected masjids, favourites, audio settings, schedules, display preferences, location, time zone and cached Board content. It preserves the installed software, update infrastructure, wired connections and shared Listen catalogue.

Playback stops as the appliance restarts. The Web UI disconnects. Leave power connected and finish setup on the touchscreen. If power fails during cleanup, the appliance retries on startup. Wait for any software installation and trial verification to finish before resetting.

If the Web UI reports an unrecognised hostname, open System using the local IP address of the appliance. A custom DNS name may be rejected even with an alias configured.

Keep the Web UI on a trusted network. Anyone who can use it on your local network can reset the appliance without a password or further touchscreen confirmation.

## Update the appliance

MasjidFrame checks for signed stable releases automatically, normally once a week. You can also open **System** on the touchscreen or in the Web UI and select **Check now**. When an update is offered, choose **Approve update** to allow the normal scheduled installation, or **Remind me in 7 days** to defer your decision. Approved updates normally install between **23:00 and 03:00** in the appliance's configured time zone, waiting while audio is active and avoiding the 15 minutes before or after a listed Adhan. An offered update is automatically approved 30 days after this appliance first detects it; reminders do not extend that deadline. A verified update can also be started with **Install now**. That action may interrupt audio and restart the appliance; confirm the on-screen prompt when ready.

![Touchscreen Updates tab showing v1.6.7-image and Check now](images/user-guide/updates-touch-v1.6.7.png)

*Updates on the touchscreen — 720 × 1280 appliance browser preview. Screenshot from v1.6.7.*

![Web UI Updates page showing installed version and Check now](images/user-guide/updates-web-v1.6.7.png)

*Updates in the Web UI. Screenshot from v1.6.7.*

During an update, the display or browser may briefly lose its connection while the appliance restarts. Leave power connected. The appliance checks its health after boot and confirms the new system after its probation period; a failed trial can roll back automatically. The **Installed version** on the System page or the version in the Web UI identifies the software now running. After a successful update, an automatic check can clear the old installation entry because that release is no longer an available update; this does not mean it was rolled back.

## Troubleshooting

| Symptom | First thing to check |
|---|---|
| The Board is blank | Confirm power and the display connection. Restart the appliance if needed. From the Web UI, check **Board → Status**. |
| MasjidBoard is not configured | Select **Set up MasjidBoard** to resume Step 2. If locations cannot load, use **Try again** or **Set up Board later**. A catalogue loading failure can occur even when an individual online board is reachable. |
| Prayer times look old | Check **Board → Status** and select **Refresh Timetables**. Cached data can remain on screen during a source outage. |
| No masjid audio | Check **Now Playing**, select **Start Listening** if stopped, and check the selected masjid and the **Listen → Audio** output. A masjid that is offline cannot play. |
| Radio does not start | Check that Listen is running, select **Play on Schedule**, and check daily Radio times and the post-masjid resume countdown. Use **Play Now** for a temporary override. |
| Master Volume is unavailable | The chosen output may have no supported hardware mixer. Adjust the separate Masjid and Radio volumes or your speakers' own control. |
| The phone cannot open the Web UI | Read the current address under **Network**, and confirm your phone can reach the appliance on the same local network. Guest Wi-Fi isolation can block access. |
| The touchscreen controls do not open | On the portrait appliance, swipe from the top for Quick Settings or from the bottom for the main controls. |
| An update seems stuck | Allow time for downloading, installation, reboot and probation. Reopen **System** after the appliance is reachable again. |

For installation, advanced diagnostics and supported systems, see the [Installation Guide](INSTALL.md). MasjidFrame depends on external live streams and timetable providers; their content and availability vary.
