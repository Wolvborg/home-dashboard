import { ref, shallowRef, onScopeDispose } from 'vue';

type Status = 'connecting' | 'open' | 'closed';

export function useEventStream<T>(url: string, event = 'message') {
  const data = shallowRef<T | null>(null);
  const status = ref<Status>('connecting');
  const error = ref<string | null>(null);

  const es = new EventSource(url);

  es.onopen = () => {
    status.value = 'open';
    error.value = null;
  };

  // Connection problem. The browser retries on its own unless it's CLOSED.
  es.onerror = () => {
    status.value = es.readyState === EventSource.CLOSED ? 'closed' : 'connecting';
  };

  es.addEventListener(event, (e) => {
    try {
      data.value = JSON.parse((e as MessageEvent).data);
    } catch {
      error.value = 'Invalid data from server';
    }
  });

  // An error sent by your Go code (see the note below)
  es.addEventListener('stats-error', (e) => {
    error.value = JSON.parse((e as MessageEvent).data).message;
  });

  onScopeDispose(() => es.close()); // closes when the component unmounts
  return { data, status, error };
}
