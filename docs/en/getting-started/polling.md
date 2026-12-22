# Polling and change history

## Synchronization and polling

After synchronization, open **Devices** and select the imported device. Review its assigned profile, credential group and connection method, then choose **Poll now**.

![Device ready for manual polling](../../images/manual-poll.png)

Wait for the run to finish. The first successful poll saves command output and creates configuration history. If it fails, open the run details instead of repeatedly starting the same poll.

## Result without changes

Choose **Poll now** again without changing anything on the device. **Data received** means that the new poll completed successfully, but the configuration matched the previous one, so no new Git commit was needed.

![Successful poll with unchanged configuration](../../images/poll-unchanged.png)

The last poll time advances while the configuration version remains unchanged. This is normal operation, not a stalled page.

## Controlled change

Only on the laboratory device, add or edit a harmless comment. Poll again. **Data received, changes detected** means that NetConfig retrieved the output and saved a new version.

Do not perform this step on production equipment without an approved change and rollback plan.

## History and version comparison

Select the device and open its polling history. Choose the two versions to compare. The diff should contain only your comment and normal changes in device-generated operational output.

![Configuration version comparison](../../images/configuration-diff.png)

The snapshot timestamp shows when that version was collected. It has a different meaning from the last successful poll time.

## Run details

Open a run to see connection attempts, the selected transport and port, individual command results, sessions, timeouts and errors. SSH authentication failure, an unreachable host and a command failure are different situations requiring different actions.

![Polling run details](../../images/run-details.png)

## Settings and next steps

Under **Settings**, configure concurrency, connection and run timeouts, retries and the optional daily schedule. Source synchronization schedules are configured separately under **Sources**.

![Polling parameters, schedule and interface language](../../images/settings-execution.png)
