import { describe, expect, it } from 'vitest'
import {
  DEBUG_IMAGES,
  buildDebugCommand,
  debugQuote,
  defaultCopyName,
  defaultTargetContainer,
  isValidPodName,
} from './debugCommand.js'

const base = { context: 'kind-klew', namespace: 'shop', pod: 'orders-7d9f', image: 'busybox' }

describe('buildDebugCommand', () => {
  it('builds an ephemeral command with a target', () => {
    const { command, error } = buildDebugCommand({ ...base, target: 'app' })
    expect(error).toBe('')
    expect(command).toBe(
      'kubectl --context kind-klew -n shop debug -it orders-7d9f --image=busybox --target=app --profile=general -- sh',
    )
  })

  it('builds an ephemeral command without a target', () => {
    expect(buildDebugCommand(base).command).toBe(
      'kubectl --context kind-klew -n shop debug -it orders-7d9f --image=busybox --profile=general -- sh',
    )
  })

  it('drops --target with --copy-to and says why', () => {
    const { command, notes } = buildDebugCommand({ ...base, target: 'app', copy: true })
    expect(command).toBe(
      'kubectl --context kind-klew -n shop debug -it orders-7d9f --image=busybox --copy-to=orders-7d9f-debug --profile=general -- sh',
    )
    expect(command).not.toContain('--target')
    expect(notes.join(' ')).toMatch(/--target/)
  })

  it('adds --share-processes only in copy mode', () => {
    expect(buildDebugCommand({ ...base, copy: true, shareProcesses: true }).command).toContain(
      '--copy-to=orders-7d9f-debug --share-processes --profile=general',
    )
    expect(buildDebugCommand({ ...base, copy: false, shareProcesses: true }).command).not.toContain('--share-processes')
  })

  it('uses a custom copy name and rejects bad ones', () => {
    expect(buildDebugCommand({ ...base, copy: true, copyName: 'orders-copy' }).command).toContain('--copy-to=orders-copy ')
    expect(buildDebugCommand({ ...base, copy: true, copyName: 'Bad_Name' }).error).toMatch(/valid pod name/)
    expect(buildDebugCommand({ ...base, copy: true, copyName: 'orders-7d9f' }).error).toMatch(/different name/)
  })

  it('never passes -c', () => {
    for (const copy of [false, true]) {
      const { command } = buildDebugCommand({ ...base, target: 'app', copy, shareProcesses: true })
      expect(command).not.toMatch(/ -c /)
      expect(command).not.toContain('--container')
    }
  })

  it('leaves out --context when there is none and adds a custom kubeconfig', () => {
    const { command } = buildDebugCommand({ ...base, context: '', kubeconfig: '/Users/me/kube configs/dev.yaml' })
    expect(command).toBe(
      "kubectl --kubeconfig '/Users/me/kube configs/dev.yaml' -n shop debug -it orders-7d9f --image=busybox --profile=general -- sh",
    )
  })

  it('keeps image references with tags, digests and registries bare', () => {
    const img = 'registry.example.com:5000/tools/netshoot@sha256:abc123'
    expect(buildDebugCommand({ ...base, image: img }).command).toContain(`--image=${img} `)
    expect(buildDebugCommand({ ...base, image: 'busybox:1.36' }).command).toContain('--image=busybox:1.36 ')
  })

  it('quotes context names with shell characters', () => {
    expect(buildDebugCommand({ ...base, context: 'arn:aws:eks:us-east-1:1234:cluster/prod' }).command)
      .toContain('--context arn:aws:eks:us-east-1:1234:cluster/prod ')
    expect(buildDebugCommand({ ...base, context: "dev's $(rm -rf ~)" }).command)
      .toContain(`--context 'dev'\\''s $(rm -rf ~)' `)
    expect(buildDebugCommand({ ...base, context: '-weird' }).command).toContain('--context=-weird ')
  })

  it('quotes namespace, pod and image values that are not plain words', () => {
    const { command } = buildDebugCommand({ ...base, namespace: 'ns;id', pod: 'p`x`', image: 'img$HOME' })
    expect(command).toContain("-n 'ns;id' ")
    expect(command).toContain("-it 'p`x`' ")
    expect(command).toContain("--image='img$HOME' ")
  })

  it('splits the shell field into words and quotes each', () => {
    expect(buildDebugCommand({ ...base, shell: 'bash -l' }).command).toMatch(/ -- bash -l$/)
    expect(buildDebugCommand({ ...base, shell: '/bin/sh -c "ls; id"' }).command).toMatch(/ -- \/bin\/sh -c '"ls;' 'id"'$/)
    expect(buildDebugCommand({ ...base, shell: '   ' }).command).toMatch(/ -- sh$/)
  })

  it('reports missing input instead of building a command', () => {
    expect(buildDebugCommand({ ...base, pod: '' }).error).toMatch(/pod/)
    expect(buildDebugCommand({ ...base, namespace: '' }).error).toMatch(/namespace/)
    expect(buildDebugCommand({ ...base, image: ' ' }).error).toMatch(/image/)
    expect(buildDebugCommand({ ...base, image: 'bad image' }).error).toMatch(/spaces/)
    expect(buildDebugCommand({ ...base, image: 'bad image' }).command).toBe('')
  })

  it('covers every flag combination consistently', () => {
    for (const copy of [false, true]) {
      for (const shareProcesses of [false, true]) {
        for (const target of ['', 'app']) {
          const { command, error } = buildDebugCommand({ ...base, copy, shareProcesses, target })
          expect(error).toBe('')
          expect(command.includes('--copy-to=')).toBe(copy)
          expect(command.includes('--target=')).toBe(!copy && Boolean(target))
          expect(command.includes('--share-processes')).toBe(copy && shareProcesses)
          expect(command.includes('--image=busybox')).toBe(true)
          expect(command.endsWith('-- sh')).toBe(true)
        }
      }
    }
  })
})

describe('debugQuote', () => {
  it('quotes empty, spaces, quotes and leading = or ~', () => {
    expect(debugQuote('')).toBe("''")
    expect(debugQuote('a b')).toBe("'a b'")
    expect(debugQuote("it's")).toBe("'it'\\''s'")
    expect(debugQuote('=ls')).toBe("'=ls'")
    expect(debugQuote('~/x')).toBe("'~/x'")
    expect(debugQuote('a=b')).toBe('a=b')
  })
})

describe('defaultCopyName', () => {
  it('appends -debug and stays a valid pod name', () => {
    expect(defaultCopyName('orders-1')).toBe('orders-1-debug')
    const long = defaultCopyName(`${'a'.repeat(250)}`)
    expect(long.length).toBeLessThanOrEqual(253)
    expect(isValidPodName(long)).toBe(true)
    expect(defaultCopyName('')).toBe('')
  })
})

describe('defaultTargetContainer', () => {
  it('prefers a container that is not running or not ready', () => {
    expect(defaultTargetContainer([
      { name: 'app', state: { state: 'Running', ready: 'true' } },
      { name: 'sidecar', state: { state: 'Waiting', ready: 'false' } },
    ])).toBe('sidecar')
    expect(defaultTargetContainer([
      { name: 'app', state: { state: 'Running', ready: 'true' } },
      { name: 'proxy', state: { state: 'Running', ready: false } },
    ])).toBe('proxy')
  })

  it('falls back to the first container', () => {
    expect(defaultTargetContainer([{ name: 'app' }, { name: 'b' }])).toBe('app')
    expect(defaultTargetContainer([])).toBe('')
  })
})

describe('DEBUG_IMAGES', () => {
  it('lists the starter images', () => {
    expect(DEBUG_IMAGES.map((i) => i.image)).toEqual(['nicolaka/netshoot', 'busybox', 'alpine', 'ubuntu'])
  })
})
